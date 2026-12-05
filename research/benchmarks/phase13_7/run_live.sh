#!/bin/bash
# Phase 13.7 live validation: sealed holdout, arms A-F, warm-latency protocol.
#
# SPENDS MONEY (GPU rental). It refuses to run unless LIVE_AUTHORIZED=1 is set
# by the person who owns the GPU account. No AICredits or Composio calls are
# made by this script.
#
# Required environment:
#   LIVE_AUTHORIZED=1
#   GPU_SSH="root@HOST"  GPU_SSH_PORT=NNNN  GPU_SSH_KEY=~/.ssh/key
#   REPS=2                       (preregistered: 2; 1 is the minimal variant)
# The GPU pod must already serve vLLM 0.10.2 + Qwen2.5-7B-Instruct-AWQ with
#   --enable-auto-tool-choice --tool-call-parser hermes --enable-prefix-caching
# and the default VLLM_HTTP_TIMEOUT_KEEP_ALIVE (5 s), as in Phase 13.6.
set -euo pipefail
[ "${LIVE_AUTHORIZED:-}" = "1" ] || { echo "refusing: set LIVE_AUTHORIZED=1 to spend GPU time"; exit 2; }
HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/../.." && pwd)
OUT=${OUT:-$ROOT/reports/phase13.7-live/$(date -u +%Y%m%dT%H%M%SZ)}
REPS=${REPS:-2}
PY=${PY:-python3}
mkdir -p "$OUT"
EXPECT=$(cat "$HERE/HOLDOUT_SHA256")

# 1. Holdout integrity and harness preflight.
$PY "$HERE/make_holdout.py" "$OUT/holdout_manifest.json" "$OUT/holdout_references.json" --validate | tee "$OUT/holdout_check.json"
GOT=$($PY -c "import json,sys;print(json.load(open(sys.argv[1]))['manifest_sha256'])" "$OUT/holdout_manifest.json")
[ "$GOT" = "$EXPECT" ] || { echo "holdout commitment mismatch: $GOT != $EXPECT"; exit 3; }

# 2. Tunnel with verbose log (channel opens/closes are evidence), then services.
ssh -N -v -E "$OUT/tunnel.log" -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 \
    -i "$GPU_SSH_KEY" -p "$GPU_SSH_PORT" -L 18000:127.0.0.1:8000 "$GPU_SSH" &
TUN=$!
trap 'kill $TUN 2>/dev/null || true; pkill -f "baton_live_" || true; pkill -f "litellm --config $HERE/configs/litellm.yaml" || true' EXIT
sleep 3
curl -s http://127.0.0.1:18000/v1/models > "$OUT/runtime_models.json"
curl -s http://127.0.0.1:18000/metrics > "$OUT/vllm_metrics_start.txt"
(cd "$ROOT" && git rev-parse HEAD > "$OUT/candidate_commit.txt")
(cd "$ROOT" && go build -trimpath -o "$OUT/baton_live_p137" ./cmd/gateway)
(cd "$ROOT" && git worktree add -f "$OUT/p136src" "${P136_COMMIT:-d2d42d4}" >/dev/null && cd "$OUT/p136src" && go build -trimpath -o "$OUT/baton_live_p136" ./cmd/gateway)
for a in C_p136_masi D_p137_transparent E_p137_recover; do
  sed "s#__REPO__#$ROOT#" "$HERE/configs/arm_$a.yaml" > "$OUT/arm_$a.yaml"
done
"$OUT/baton_live_p136" --config "$OUT/arm_C_p136_masi.yaml" > "$OUT/baton_C.log" 2>&1 &
"$OUT/baton_live_p137" --config "$OUT/arm_D_p137_transparent.yaml" > "$OUT/baton_D.log" 2>&1 &
"$OUT/baton_live_p137" --config "$OUT/arm_E_p137_recover.yaml" > "$OUT/baton_E.log" 2>&1 &
litellm --version > "$OUT/litellm_version.txt" 2>&1 || true
litellm --config "$HERE/configs/litellm.yaml" --host 127.0.0.1 --port 18101 > "$OUT/litellm.log" 2>&1 &
sleep 8

declare -A URL=( [A]=http://127.0.0.1:18000/v1 [B]=http://127.0.0.1:18101/v1 [C]=http://127.0.0.1:18102/v1
                 [D]=http://127.0.0.1:18103/v1 [E]=http://127.0.0.1:18104/v1 [F]=http://127.0.0.1:18000/v1 )
MODEL=qwen2.5-7b-instruct-awq

# 3. Holdout: REPS repetitions, arm order rotated per repetition (preregistered).
for rep in $(seq 1 "$REPS"); do
  ORDER=$($PY -c "import random,sys;a=list('ABCDEF');random.Random(13700+int(sys.argv[1])).shuffle(a);print(' '.join(a))" "$rep")
  echo "rep $rep order $ORDER" | tee -a "$OUT/order.txt"
  for arm in $ORDER; do
    extra=""; [ "$arm" = F ] && extra="--transform drop-root-ap-false"
    $PY "$HERE/runner.py" --base-url "${URL[$arm]}" --model "$MODEL" --token local \
        --manifest "$OUT/holdout_manifest.json" --out "$OUT/holdout_${arm}_r$rep.jsonl" --condition "$arm" $extra
    curl -s http://127.0.0.1:18000/metrics > "$OUT/vllm_metrics_after_${arm}_r$rep.txt"
  done
done

# 4. Warm-cache latency protocol (30 interleaved cold/warm pairs per arm).
$PY "$HERE/warm_latency.py" --metrics http://127.0.0.1:18000/metrics --n 30 --out "$OUT/warm_latency.jsonl" \
    "A=${URL[A]}=$MODEL" "B=${URL[B]}=$MODEL" "D=${URL[D]}=$MODEL"

# 5. Preregistered analysis (per repetition and pooled).
for rep in $(seq 1 "$REPS"); do
  $PY "$HERE/analyze_live.py" "$OUT/holdout_manifest.json" "$OUT/analysis_r$rep.json" \
      $(for a in A B C D E F; do echo "$a=$OUT/holdout_${a}_r$rep.jsonl"; done)
done
echo "done: $OUT  (stop the GPU pod now; this script does not terminate it)"
