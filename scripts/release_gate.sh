#!/usr/bin/env bash
# Baton release gate (formerly apex_final_verify.sh) — executable verification on a
# network-enabled Linux/WSL2 host. Runs every gate the build sandbox could
# not: real-dependency suite, matched binaries (BASE_REF, default 4433b7e, vs HEAD),
# selector differential with verified hash seeds, focused fuzz, binary
# qualification smoke, binary network fault matrix, executable benchmarks
# with a preregistered regression gate, container smoke, release build, and
# (SOAK=1) the in-process soak, a 30-minute representative network soak of
# the release binary and a separate 10-minute adversarial network soak.
#
#   SOAK=1 scripts/release_gate.sh          # full closure (~2.5 h)
#   scripts/release_gate.sh                 # without soak: INCOMPLETE
#   OUT=/tmp/ev QUICK=1 scripts/release_gate.sh   # short benchmarks: INCOMPLETE
#   BASE_REF=4433b7e scripts/release_gate.sh       # compare against the qualification commit
#                                                   (the default baseline)
#
# Every step runs even if an earlier one failed; exit codes are in
# $OUT/summary.txt. overall=PASS only if every mandatory step ran and passed;
# a skipped mandatory step (SKIP_*, QUICK, no SOAK) gives overall=INCOMPLETE
# and exit 2. No paid service is contacted: all inference goes to local mocks.
set -uo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
OUT="${OUT:-$ROOT/../apex-final-evidence}"
mkdir -p "$OUT" && OUT="$(cd "$OUT" && pwd)"
BIN="$OUT/bin"; mkdir -p "$BIN"
GO="${GO:-go}"
DUR="${DUR:-15s}"; [ "${QUICK:-0}" = 1 ] && DUR=4s
REPEATS="${REPEATS:-5}"; [ "${QUICK:-0}" = 1 ] && REPEATS=1
TOKEN="apex-verify-$(head -c 12 /dev/urandom | od -An -tx1 | tr -d ' \n')"
export BATON_VERIFY_TOKEN="$TOKEN"
status=0
SKIPPED=""
: > "$OUT/summary.txt"
skip() { note "$1 SKIPPED ($2)"; SKIPPED="$SKIPPED $1"; }
note() { echo "$*" | tee -a "$OUT/summary.txt"; }
step() {
  local name="$1"; shift
  local t0=$(date +%s)
  "$@" > "$OUT/$name.log" 2>&1
  local rc=$?
  note "$name exit=$rc seconds=$(( $(date +%s) - t0 ))"
  [ $rc -eq 0 ] || status=1
  return $rc
}
cleanup() { [ -n "${PIDS:-}" ] && kill $PIDS 2>/dev/null; docker rm -f apex-smoke >/dev/null 2>&1 || true; }
trap cleanup EXIT
PIDS=""

note "source_commit=$(git rev-parse HEAD) tree=$(git rev-parse HEAD^{tree}) dirty=$([ -n "$(git status --porcelain)" ] && echo yes || echo no)"
note "go=$($GO version) cgo=$($GO env CGO_ENABLED) os=$(uname -sr) cpus=$(nproc) mem_kb=$(awk '/MemTotal/{print $2}' /proc/meminfo)"
note "docker=$(docker version --format '{{.Server.Version}}' 2>/dev/null || echo unavailable)"

# ---------- Stage 0: genuine dependencies, full suite ----------
step mod_download $GO mod download
step mod_verify $GO mod verify
tidy_check() { cp go.mod "$OUT/go.mod.before"; cp go.sum "$OUT/go.sum.before"; $GO mod tidy && diff -u "$OUT/go.mod.before" go.mod && diff -u "$OUT/go.sum.before" go.sum; local rc=$?; cp "$OUT/go.mod.before" go.mod; cp "$OUT/go.sum.before" go.sum; return $rc; }
step mod_tidy_unchanged tidy_check
step build_all $GO build ./...
step vet_all $GO vet ./...
step test_all $GO test -count=1 ./...
step race_all env CGO_ENABLED=1 $GO test -race -count=1 ./...
step list_packages sh -c "$GO list ./... | tee $OUT/packages.txt | wc -l"

# ---------- Research equivalence (Python reference, unmodified) ----------
seldiff() {
  $GO build -o "$BIN/seldiff" ./tools/apex/seldiff || return 1
  local rc=0 P="$OUT/seldiff_hashseed_proof.txt"; : > "$P"
  # python -I implies -E, which ignores PYTHONHASHSEED: earlier evidence that
  # labelled runs with seeds was produced with random per-process seeds.
  # -P -s keeps the isolation that matters here (no script-dir or user
  # site-packages on sys.path) while honouring PYTHONHASHSEED.
  PY() { env -u PYTHONPATH -u PYTHONHOME -u PYTHONSTARTUP PYTHONHASHSEED="$1" python3 -P -s "${@:2}"; }
  local probe='import sys; print(sys.flags.hash_randomization, hash("baton-seed-probe"))'
  echo "control: python3 -I with PYTHONHASHSEED=15838 twice -> $(PYTHONHASHSEED=15838 python3 -I -c "$probe") / $(PYTHONHASHSEED=15838 python3 -I -c "$probe") (differ => -I ignored the seed)" >> "$P"
  for s in 1 2 3 4; do
    local n=3000; [ $s -gt 1 ] && n=5000
    local hs; case $s in 1) hs=0;; 2) hs=15838;; 3) hs=23757;; 4) hs=random;; esac
    local a b; a=$(PY $hs -c "$probe"); b=$(PY $hs -c "$probe")
    echo "run=$s PYTHONHASHSEED=$hs probe1=[$a] probe2=[$b]" >> "$P"
    if [ "$hs" != random ]; then
      [ "$a" = "$b" ] || { echo "hash seed $hs not applied" >> "$P"; rc=1; }
      [ "$hs" = 0 ] && { [ "${a%% *}" = 0 ] || rc=1; }
    fi
    PY $hs tools/apex/seldiff/pyref.py --cases $n --seed $s > "$OUT/cases_s$s.jsonl" || rc=1
    "$BIN/seldiff" < "$OUT/cases_s$s.jsonl" > "$OUT/go_s$s.jsonl" || rc=1
    PY $hs tools/apex/seldiff/pyref.py --compare "$OUT/cases_s$s.jsonl" "$OUT/go_s$s.jsonl" > /dev/null 2>> "$OUT/seldiff_summary.txt" || rc=1
  done
  cat "$P" "$OUT/seldiff_summary.txt"; return $rc
}
step selector_differential seldiff

# ---------- Focused fuzz (changed code) ----------
fuzz() {
  local ft="${FUZZTIME:-60s}" rc=0 t trc
  for t in "internal/schema FuzzPhase106Compile" "internal/schema FuzzUnenforcedSubset" "internal/compat FuzzGeminiToolName" \
           "internal/compat FuzzPrepareSafety" "internal/compat FuzzScanTopLevel" "internal/protocol FuzzSSEDecoder" \
           "internal/toolselect FuzzPlan" "internal/toolselect FuzzPyDumps" "internal/gateway FuzzReadBody" \
           "internal/gateway FuzzInvalidOutputNeverBadGateway" "internal/reliability FuzzDoubleEscapeSafety"; do
    set -- $t
    $GO test -run '^$' -fuzz "^$2\$" -fuzztime "$ft" ./$1 > "$OUT/fuzz_$2.log" 2>&1
    trc=$?
    [ $trc -eq 0 ] || rc=1
    echo "{\"target\":\"$2\",\"package\":\"$1\",\"exit\":$trc,\"fuzztime\":\"$ft\",\"last\":\"$(grep -o 'execs: [0-9]*' "$OUT/fuzz_$2.log" | tail -1)\"}" | tee -a "$OUT/fuzz_results.jsonl"
  done
  return $rc
}
: > "$OUT/fuzz_results.jsonl"
if [ "${SKIP_FUZZ:-0}" = 1 ]; then skip fuzz_focused SKIP_FUZZ=1; else step fuzz_focused fuzz; fi

# ---------- Matched binaries: baseline ("rc1" labels; BASE_REF, default 4433b7e = live-qualified build) vs HEAD ----------
build_pair() {
  local flags=(-trimpath -ldflags "-s -w")
  CGO_ENABLED=0 $GO build "${flags[@]}" -o "$BIN/baton-final" ./cmd/gateway || return 1
  CGO_ENABLED=0 $GO build -trimpath -o "$BIN/baton-final-unstripped" ./cmd/gateway || return 1
  rm -rf "$OUT/rc1-src" && git worktree add -f --detach "$OUT/rc1-src" "${BASE_REF:-4433b7e}" >/dev/null || return 1
  (cd "$OUT/rc1-src" && CGO_ENABLED=0 $GO build "${flags[@]}" -o "$BIN/baton-rc1" ./cmd/gateway && CGO_ENABLED=0 $GO build -trimpath -o "$BIN/baton-rc1-unstripped" ./cmd/gateway) || return 1
  git worktree remove --force "$OUT/rc1-src"
  ls -l "$BIN"/baton-*; $GO version -m "$BIN/baton-final" | head -20
}
step build_binaries build_pair

# ---------- Binary qualification smoke (all Baton arms) ----------
step qualification_smoke python3 -I tools/apex/qualsmoke/qualsmoke.py --baton "$BIN/baton-final" --out "$OUT/qualification_smoke_results.jsonl"

# ---------- Binary network fault matrix ----------
fault_matrix() {
  $GO build -o "$BIN/faultmatrix" ./tools/apex/faultmatrix || return 1
  # The expectation table must be the committed one (no silent edits).
  "$BIN/faultmatrix" -prereg > "$OUT/fault_matrix_expectations.jsonl" || return 1
  diff -u "${FAULT_EXPECT:-reports/release-candidate/fault_matrix_expectations_rc.jsonl}" "$OUT/fault_matrix_expectations.jsonl" || { echo "expectations differ from the committed table"; return 1; }
  "$BIN/faultmatrix" -baton "$BIN/baton-final" -profiles "$ROOT/profiles/models" -out "$OUT/fault_matrix_results.jsonl"
}
step fault_matrix fault_matrix

# ---------- Pinned LiteLLM smoke arm (optional; never installed by this script) ----------
litellm_arm() {
  local want; want=$(cat tools/apex/litellm_pin.txt)
  local have; have=$(python3 -c 'import importlib.metadata as m; print(m.version("litellm"))' 2>/dev/null || true)
  if [ -z "$have" ] || [ "$have" != "$want" ]; then
    echo "{\"arm\":\"B_litellm\",\"classification\":\"UNQUALIFIED\",\"reason\":\"litellm $want not installed (found: ${have:-none})\"}" | tee "$OUT/litellm_arm.jsonl"
    return 0
  fi
  local mp=19600 lp=19610
  python3 -I tools/apex/qualsmoke/qualsmoke.py --mock-only $mp > "$OUT/litellm_mock.log" 2>&1 & local mpid=$!
  litellm --model openai/qwen2.5-0.5b-instruct --api_base "http://127.0.0.1:$mp/v1" --port $lp > "$OUT/litellm.log" 2>&1 & local lpid=$!
  PIDS="$PIDS $mpid $lpid"
  for _ in $(seq 150); do curl -s -o /dev/null "http://127.0.0.1:$lp/health/liveliness" && break; sleep 0.2; done
  mkbody 64 0 "$OUT/l_small.json"; mkbody 64 1 "$OUT/l_stream.json"
  local rc=0
  for b in l_small l_stream; do
    "$BIN/loadgen" -strict -url "http://127.0.0.1:$lp/v1/chat/completions" -body "$OUT/$b.json" -c 4 -d 5s -warmup 1s -label "litellm/$b" -H "Authorization: Bearer sk-local" >> "$OUT/litellm_arm.jsonl" || rc=1
  done
  kill $lpid $mpid; return $rc
}
step litellm_arm litellm_arm

# ---------- Executable performance ----------
mkbody() { # mkbody <bytes> <stream> <file>
  # Streaming bodies declare the "edit" tool that benchmarks/mockvllm streams
  # a call to, so the stream benchmark measures a valid agent turn (a
  # streamed, validated tool call). Without it every Baton stream ended in
  # an error event for an undeclared tool, which the old load generator
  # counted as success.
  python3 -I -c "
import json,sys
n=int(sys.argv[1]); st=sys.argv[2]=='1'
b={'model':'qwen2.5-0.5b-instruct','stream':st,'messages':[{'role':'user','content':'x'*n}]}
if st:
    b['tools']=[{'type':'function','function':{'name':'edit','description':'Edit a file','parameters':{'type':'object','properties':{'path':{'type':'string'},'line':{'type':'integer'}},'required':['path','line']}}}]
print(json.dumps(b))" "$1" "$2" > "$3"
}
mkcatalog() { # 120-tool catalog request
  python3 -I -c "
import json
tools=[{'type':'function','function':{'name':('read_file','write_file')[i] if i<2 else 'svc_%d'%i,'description':'manage invoices customers orders op %d'%i,'parameters':{'type':'object','properties':{'id':{'type':'string'}},'required':['id']}}} for i in range(120)]
print(json.dumps({'model':'qwen2.5-0.5b-instruct','messages':[{'role':'user','content':'update invoice'}],'tools':tools}))" > "$1"
}
mkstructured() {
  python3 -I -c "
import json
s={'type':'object','properties':{'name':{'type':'string'},'port':{'type':'integer','minimum':1}},'required':['name','port'],'additionalProperties':False}
print(json.dumps({'model':'qwen2.5-0.5b-instruct','messages':[{'role':'user','content':'config'}],'response_format':{'type':'json_schema','json_schema':{'name':'c','schema':s}}}))" > "$1"
}
perfcfg() { # perfcfg <port> <upstream> <catalog on|off>
  local cat="mode: off"
  [ "$3" = on ] && cat=$'mode: experimental\n  min_tools: 20\n  k: 8\n  core: [read_file, write_file]'
  cat <<EOF
server:
  addr: "127.0.0.1:$1"
  max_body_bytes: 41943040
  profiles_dir: "$ROOT/profiles/models"
auth:
  required: true
  tokens:
    - token_env: BATON_VERIFY_TOKEN
      id: verify
      tenant: verify
model:
  id: qwen2.5-0.5b-instruct
  execution: native
backend:
  name: vllm
  type: openai
  base_url: "http://127.0.0.1:$2"
  model: qwen2.5-0.5b-instruct
  timeout: 60s
  max_retries: 0
security:
  rate_limit_rps: 0
  max_concurrent: 4096
  max_concurrent_per_tenant: 4096
  allowed_backend_hosts: [127.0.0.1]
reliability:
  max_buffer_bytes: 41943040
sessions:
  enabled: false
tool_catalog:
  $cat
EOF
}
waitport() { for _ in $(seq 100); do curl -s -o /dev/null "http://127.0.0.1:$1/healthz" && return 0; sleep 0.1; done; return 1; }
rss_kb() { awk '/VmRSS/{print $2}' /proc/$1/status 2>/dev/null; }
perf() {
  $GO build -o "$BIN/loadgen" ./tools/apex/loadgen && $GO build -o "$BIN/mockvllm" ./benchmarks/mockvllm || return 1
  local mp=19300; "$BIN/mockvllm" -addr 127.0.0.1:$mp > "$OUT/mockvllm.log" 2>&1 & local mpid=$!; PIDS="$PIDS $mpid"; sleep 0.5
  mkbody 64 0 "$OUT/b_small.json"; mkbody 64 1 "$OUT/b_stream.json"; mkcatalog "$OUT/b_catalog.json"; mkstructured "$OUT/b_structured.json"
  for sz in 1024 10240 102400 1048576 4194304 8388608 16777216 33554432; do mkbody $sz 0 "$OUT/b_$sz.json"; done
  local R="$OUT/performance_samples.jsonl"; : > "$R"
  run_rep() { # run_rep <label> <url> <pid-or-0> <auth> <rep>
    local label=$1 url=$2 pid=$3 auth=$4 rep=$5 h=(); [ "$auth" = 1 ] && h=(-H "Authorization: Bearer $TOKEN")
    for c in 1 8 32 64 128 256; do
      "$BIN/loadgen" -url "$url" -body "$OUT/b_small.json" -c $c -d $DUR -warmup 1s -label "$label/small/c$c/r$rep" "${h[@]}" >> "$R"
    done
    [ "${QUICK:-0}" = 1 ] || for c in 500 1000; do
      "$BIN/loadgen" -url "$url" -body "$OUT/b_small.json" -c $c -d $DUR -warmup 1s -label "$label/small/c$c/r$rep" "${h[@]}" >> "$R"
    done
    "$BIN/loadgen" -url "$url" -body "$OUT/b_stream.json" -c 32 -d $DUR -warmup 1s -label "$label/stream/c32/r$rep" "${h[@]}" >> "$R"
    for sz in 1024 10240 102400 1048576 4194304 8388608 16777216 33554432; do
      "$BIN/loadgen" -url "$url" -body "$OUT/b_$sz.json" -c 4 -d $DUR -warmup 1s -label "$label/body$sz/c4/r$rep" "${h[@]}" >> "$R"
    done
    [ "$pid" != 0 ] && echo "{\"label\":\"$label/rss_after_r$rep\",\"rss_kb\":$(rss_kb $pid)}" >> "$R"
  }
  for rep in $(seq $REPEATS); do run_rep direct "http://127.0.0.1:$mp/v1/chat/completions" 0 0 $rep; done
  # rc1 and final alternate rep by rep (ABBA order, fresh process each rep)
  # so host drift on a shared machine hits both equally. The first run of
  # this closure measured them in two blocks and saw +-10% drift between
  # blocks of the same binary.
  local port=19310
  for b in rc1 final; do perfcfg $port $mp off > "$OUT/perf_$b.yaml"; done
  for rep in $(seq $REPEATS); do
    local order="rc1 final"; [ $((rep % 2)) = 0 ] && order="final rc1"
    for b in $order; do
      "$BIN/baton-$b" -config "$OUT/perf_$b.yaml" > "$OUT/perf_$b.log" 2>&1 & local bp=$!; PIDS="$PIDS $bp"
      waitport $port || { echo "baton-$b did not start"; cat "$OUT/perf_$b.log"; return 1; }
      [ $rep = 1 ] && echo "{\"label\":\"$b/idle\",\"rss_kb\":$(rss_kb $bp)}" >> "$R"
      run_rep "$b" "http://127.0.0.1:$port/v1/chat/completions" $bp 1 $rep
      kill $bp; wait $bp 2>/dev/null
    done
  done
  port=$((port+2))
  # Intelligence overhead on the final binary: same 120-tool request, policy off vs on.
  for cat in off on; do
    perfcfg $port $mp $cat > "$OUT/perf_catalog_$cat.yaml"
    "$BIN/baton-final" -config "$OUT/perf_catalog_$cat.yaml" > "$OUT/perf_catalog_$cat.log" 2>&1 & local cp=$!; PIDS="$PIDS $cp"
    waitport $port || return 1
    local act=(-forbid-header X-Baton-Tool-Catalog-Selected); [ $cat = on ] && act=(-require-header X-Baton-Tool-Catalog-Selected)
    for rep in $(seq $REPEATS); do
      "$BIN/loadgen" -url "http://127.0.0.1:$port/v1/chat/completions" -body "$OUT/b_catalog.json" -c 8 -d $DUR -warmup 1s -label "final/catalog120_$cat/c8/r$rep" "${act[@]}" -H "Authorization: Bearer $TOKEN" >> "$R"
    done
    if [ $cat = off ]; then
      # Structured-output validation (observe) on the same process: every
      # response must carry X-Baton-Response-Validation, proving it ran.
      for rep in $(seq $REPEATS); do
        "$BIN/loadgen" -url "http://127.0.0.1:$port/v1/chat/completions" -body "$OUT/b_structured.json" -c 8 -d $DUR -warmup 1s -label "final/structured_observe/c8/r$rep" -require-header X-Baton-Response-Validation -H "Authorization: Bearer $TOKEN" >> "$R"
      done
    fi
    kill $cp; wait $cp 2>/dev/null; port=$((port+1))
  done
  kill $mpid
  # Go benchmarks: selector (rc1 numbers are in the Apex evidence) and handler.
  $GO test -run '^$' -bench 'BenchmarkPlan' -benchtime 1s -count $REPEATS ./internal/toolselect > "$OUT/bench_selector.txt"
  $GO test -run '^$' -bench 'BenchmarkP13Handler|BenchmarkApexToolCatalog' -benchtime 1s -count $REPEATS ./internal/gateway > "$OUT/bench_gateway.txt"
  $GO test -run '^$' -bench 'BenchmarkP13Handler' -benchtime 1s -count 1 -cpuprofile "$OUT/cpu.pprof" -memprofile "$OUT/mem.pprof" ./internal/gateway > /dev/null
  $GO tool pprof -top -nodecount=25 "$OUT/cpu.pprof" > "$OUT/cpu_top.txt" 2>/dev/null
  $GO tool pprof -top -sample_index=alloc_space -nodecount=25 "$OUT/mem.pprof" > "$OUT/alloc_top.txt" 2>/dev/null
  wc -l "$R"
}
if [ "${SKIP_PERF:-0}" = 1 ]; then skip performance SKIP_PERF=1; skip performance_gate SKIP_PERF=1
else
  step performance perf
  step perfgate_selftest python3 -I tools/apex/perfgate_selftest.py
  step performance_gate sh -c "python3 -I tools/apex/perfgate.py tools/apex/perf_thresholds.json '$OUT/performance_samples.jsonl' > '$OUT/perf_gate.json'; rc=\$?; cat '$OUT/perf_gate.json'; exit \$rc"
  [ "${QUICK:-0}" = 1 ] && skip performance_full_duration QUICK=1
fi

# ---------- Container ----------
container_smoke() {
  docker version >/dev/null 2>&1 || { echo "docker unavailable"; return 1; }
  [ -f "$OUT/b_catalog.json" ] || mkcatalog "$OUT/b_catalog.json"
  [ -f "$OUT/b_33554432.json" ] || mkbody 33554432 0 "$OUT/b_33554432.json"
  docker build -t baton:apex-final -f "${DOCKERFILE:-Dockerfile}" ${DOCKER_BUILD_ARGS:-} --build-arg COMMIT="$(git rev-parse HEAD)" . || return 1
  docker image inspect baton:apex-final --format '{{.Id}} {{.Size}}' | tee "$OUT/container_identity.txt"
  local mp=19400 port=19410 R="$OUT/container_smoke_results.jsonl"; : > "$R"
  python3 -I tools/apex/qualsmoke/qualsmoke.py --mock-only $mp > "$OUT/container_mock.log" 2>&1 & local mpid=$!; PIDS="$PIDS $mpid"
  sed -e "s#$ROOT/profiles/models#/app/profiles/models#" <(perfcfg $port $mp on) > "$OUT/container.yaml"
  printf 'generation:\n  runtime: vllm-0.10\n  response_format_validation: enforce\n' >> "$OUT/container.yaml"
  chmod 644 "$OUT/container.yaml"
  docker run -d --name apex-smoke --network host -e BATON_VERIFY_TOKEN="$TOKEN" \
    -v "$OUT/container.yaml:/app/configs/smoke.yaml:ro" baton:apex-final -config /app/configs/smoke.yaml > /dev/null || return 1
  waitport $port || { docker logs apex-smoke; return 1; }
  local rc=0 A=(-H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")
  check() { # check <name> <expected-status> <curl args...>
    local name=$1 want=$2; shift 2
    local got; got=$(curl -s -o "$OUT/c_$name.body" -D "$OUT/c_$name.hdr" -w '%{http_code}' "$@")
    local ok=false; [ "$got" = "$want" ] && ok=true
    echo "{\"case\":\"$name\",\"want\":\"$want\",\"status\":\"$got\",\"pass\":$ok}" >> "$R"; $ok || rc=1
  }
  local U="http://127.0.0.1:$port"
  docker run --rm baton:apex-final -version > "$OUT/c_version.txt" 2>&1 && grep -q "$(sed -n 's/^\tVersion *= "\(.*\)"/\1/p' internal/version/version.go)" "$OUT/c_version.txt" || rc=1
  check healthz 200 "$U/healthz"
  check readyz 200 "$U/readyz"
  check unauthenticated 401 -H "Content-Type: application/json" -X POST "$U/v1/chat/completions" -d '{}'
  check plain 200 "${A[@]}" -X POST "$U/v1/chat/completions" -d '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}]}'
  check stream 200 "${A[@]}" -X POST "$U/v1/chat/completions" -d '{"model":"qwen2.5-0.5b-instruct","stream":true,"messages":[{"role":"user","content":"hi"}]}'
  check catalog_pruned 200 "${A[@]}" -X POST "$U/v1/chat/completions" --data-binary @"$OUT/b_catalog.json"
  grep -qi 'x-baton-tool-catalog-selected' "$OUT/c_catalog_pruned.hdr" || rc=1
  local sch='{"type":"object","properties":{"name":{"type":"string"},"port":{"type":"integer","minimum":1},"tags":{"type":"array","items":{"type":"string"}}},"required":["name","port","tags"],"additionalProperties":false}'
  check structured_valid 200 "${A[@]}" -X POST "$U/v1/chat/completions" -d "{\"model\":\"qwen2.5-0.5b-instruct\",\"messages\":[{\"role\":\"user\",\"content\":\"c\"}],\"response_format\":{\"type\":\"json_schema\",\"json_schema\":{\"name\":\"c\",\"schema\":$sch}}}"
  curl -s "127.0.0.1:$mp/__bad_structured" > /dev/null
  check structured_violation 422 "${A[@]}" -X POST "$U/v1/chat/completions" -d "{\"model\":\"qwen2.5-0.5b-instruct\",\"messages\":[{\"role\":\"user\",\"content\":\"c\"}],\"response_format\":{\"type\":\"json_schema\",\"json_schema\":{\"name\":\"c\",\"schema\":$sch}}}"
  curl -s "127.0.0.1:$mp/__good_structured" > /dev/null
  local before; before=$(curl -s "127.0.0.1:$mp/__requests" | python3 -I -c 'import json,sys;print(len(json.load(sys.stdin)))')
  check unenforceable_schema 422 "${A[@]}" -X POST "$U/v1/chat/completions" -d '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"c"}],"response_format":{"type":"json_schema","json_schema":{"name":"c","schema":{"type":"object","dependentRequired":{"a":["b"]}}}}}'
  local after; after=$(curl -s "127.0.0.1:$mp/__requests" | python3 -I -c 'import json,sys;print(len(json.load(sys.stdin)))')
  [ "$before" = "$after" ] || { echo "unenforceable schema reached upstream"; rc=1; }
  check cancel 000 "${A[@]}" -H "Expect:" -m 0.05 -X POST "$U/v1/chat/completions" --data-binary @"$OUT/b_33554432.json"
  local t0=$(date +%s); docker stop --time 20 apex-smoke > /dev/null
  local code; code=$(docker inspect apex-smoke --format '{{.State.ExitCode}}')
  echo "{\"case\":\"graceful_shutdown\",\"exit_code\":$code,\"seconds\":$(( $(date +%s) - t0 )),\"pass\":$([ "$code" = 0 ] && echo true || echo false)}" >> "$R"
  [ "$code" = 0 ] || rc=1
  docker logs apex-smoke > "$OUT/container.log" 2>&1
  grep -q "$TOKEN" "$OUT/container.log" && { echo "token leaked into container log"; rc=1; }
  docker save baton:apex-final | gzip -1 > "$OUT/baton-apex-final-image.tar.gz"
  kill $mpid; return $rc
}
if [ "${SKIP_DOCKER:-0}" = 1 ]; then skip container_smoke SKIP_DOCKER=1; else step container_smoke container_smoke; fi

# ---------- Release ----------
release() { git diff --quiet && git diff --cached --quiet || { echo "dirty tree"; return 1; }; OUT="$OUT/dist" bash scripts/build_release.sh; }
step release_build release

# ---------- Soak (SOAK=1, mandatory for closure, ~90 min) ----------
soak_inprocess() {
  BATON_APEX_SOAK=30m BATON_APEX_ADVERSARIAL=10m BATON_APEX_SOAK_OUT="$OUT/soak_inprocess.jsonl" \
    $GO test -count=1 -run '^TestApexSoak$' -timeout 0 -v ./internal/gateway
}
# Representative 30-minute network soak of the release binary: mixed small,
# streaming, 120-tool catalog and 1 MiB requests over real TCP. Every load
# generator must exit 0 with failed == 0 and the Baton process must stay
# alive for the whole run.
soak_network() {
  [ -x "$BIN/loadgen" ] && [ -x "$BIN/mockvllm" ] || { $GO build -o "$BIN/loadgen" ./tools/apex/loadgen && $GO build -o "$BIN/mockvllm" ./benchmarks/mockvllm; } || return 1
  for f in b_small:"mkbody 64 0" b_stream:"mkbody 64 1" b_1048576:"mkbody 1048576 0"; do [ -f "$OUT/${f%%:*}.json" ] || ${f#*:} "$OUT/${f%%:*}.json"; done
  [ -f "$OUT/b_catalog.json" ] || mkcatalog "$OUT/b_catalog.json"
  local mp=19500 port=19510 S="$OUT/soak_network.jsonl" D="${SOAK_NET_DURATION:-30m}"; : > "$S"
  "$BIN/mockvllm" -addr 127.0.0.1:$mp > "$OUT/soak_mock.log" 2>&1 & local mpid=$!; PIDS="$PIDS $mpid"
  perfcfg $port $mp on > "$OUT/soak.yaml"
  "$BIN/baton-final" -config "$OUT/soak.yaml" > "$OUT/soak_baton.log" 2>&1 & local bp=$!; PIDS="$PIDS $bp"
  waitport $port || return 1
  sample() { echo "{\"t\":\"$(date -u +%FT%TZ)\",\"phase\":\"$1\",\"rss_kb\":$(rss_kb $bp),\"fds\":$(ls /proc/$bp/fd | wc -l),\"threads\":$(awk '/Threads/{print $2}' /proc/$bp/status)}" >> "$S"; }
  sample idle_before
  local pids=() rc=0
  for body in b_small b_stream b_catalog b_1048576; do
    local act=(); [ $body = b_catalog ] && act=(-require-header X-Baton-Tool-Catalog-Selected)
    "$BIN/loadgen" -strict -url "http://127.0.0.1:$port/v1/chat/completions" -body "$OUT/$body.json" -c 16 -d "$D" -warmup 0s -label "soak_network/$body" "${act[@]}" -H "Authorization: Bearer $TOKEN" >> "$S" &
    pids+=($!)
  done
  local alive=1
  while :; do
    local running=0; for p in "${pids[@]}"; do kill -0 $p 2>/dev/null && running=1; done
    [ $running = 1 ] || break
    kill -0 $bp 2>/dev/null || { alive=0; echo "baton exited during the soak"; break; }
    sample load; sleep 10
  done
  for p in "${pids[@]}"; do wait $p || { echo "loadgen pid $p exit=$?"; rc=1; }; done
  [ $alive = 1 ] && kill -0 $bp 2>/dev/null || { echo "baton not alive at end of soak"; rc=1; }
  # Idle upstream connections stay pooled for idle_conn_timeout (90 s
  # default); sample after it so pooled sockets are not mistaken for leaks.
  sleep 100; sample idle_after
  python3 -I - "$S" <<'PY' || rc=1
import json, sys
rows = [json.loads(l) for l in open(sys.argv[1]) if l.strip()]
lg = [r for r in rows if "rps" in r]
bad = [r["label"] for r in lg if r.get("failed") or not r.get("ok")]
smp = [r for r in rows if r.get("phase") in ("idle_before", "load", "idle_after")]
before = next(r for r in smp if r["phase"] == "idle_before"); after = smp[-1]
load = [r for r in smp if r["phase"] == "load"]
# Leak test: mean RSS of the last quarter vs the second quarter of the load
# phase (warm-up excluded); GC sawtooth averages out, steady growth does not.
q = len(load) // 4
mean = lambda xs: sum(r["rss_kb"] for r in xs) / max(1, len(xs))
growth = mean(load[3*q:]) / max(1, mean(load[q:2*q])) if q else 0
summary = {"loadgens": len(lg), "failed_labels": bad, "fds_before": before["fds"], "fds_after": after["fds"],
           "rss_last_quarter_over_second_quarter": round(growth, 3)}
ok = len(lg) == 4 and not bad and after["fds"] <= before["fds"] + 16 and growth <= 1.25
summary["pass"] = ok
print(json.dumps(summary)); sys.exit(0 if ok else 1)
PY
  kill $bp $mpid; wait $bp 2>/dev/null; return $rc
}
# Separate 10-minute adversarial network soak after the representative one:
# every upstream fault interleaved with healthy traffic against the release
# binary, then recovery checks (faultkit.Runner.Soak).
soak_adversarial() {
  [ -x "$BIN/faultmatrix" ] || $GO build -o "$BIN/faultmatrix" ./tools/apex/faultmatrix || return 1
  "$BIN/faultmatrix" -baton "$BIN/baton-final" -profiles "$ROOT/profiles/models" -soak "${SOAK_ADV_DURATION:-10m}" -workers 16 -out "$OUT/soak_adversarial.jsonl"
}
if [ "${SOAK:-0}" = 1 ]; then
  step soak_inprocess soak_inprocess
  step soak_network soak_network
  step soak_adversarial soak_adversarial
else
  skip soak_inprocess "SOAK!=1"; skip soak_network "SOAK!=1"; skip soak_adversarial "SOAK!=1"
fi

if [ $status != 0 ]; then
  note "overall=FAIL"
  exit 1
elif [ -n "$SKIPPED" ]; then
  note "overall=INCOMPLETE skipped:$SKIPPED"
  exit 2
fi
note "overall=PASS"
exit 0
