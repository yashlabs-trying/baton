# Phase 10 GPU bundle: runbook (NOT EXECUTED, needs separate authorization)

Reuses the Phase 9 machine image, model, harness and capture format. One GPU,
one vLLM server, seven arms through capture proxies. Nothing here spends
money until someone rents the GPU.

## 0. Pin the runtime (same as Phase 9, plus what Phase 9 did not record)

```bash
python3 -m vllm.entrypoints.openai.api_server --model /root/qwen7b \
  --served-model-name qwen2.5-7b-instruct-awq --max-model-len 16384 \
  --enable-auto-tool-choice --tool-call-parser hermes \
  --gpu-memory-utilization 0.85 --host 127.0.0.1 --port 8000
bash tools/gpu_p9/collect_env.sh > reports/phase10/live/environment.txt
# Phase 9 gaps; record all three before any arm runs:
cat /root/qwen7b/config.json | sha256sum            >> reports/phase10/live/environment.txt
python3 - <<'EOF' >> reports/phase10/live/environment.txt
import json,hashlib; t=json.load(open('/root/qwen7b/tokenizer_config.json'))['chat_template']
print('chat_template_sha256', hashlib.sha256(t.encode()).hexdigest())
EOF
curl -s http://127.0.0.1:8000/version >> reports/phase10/live/environment.txt
env | grep -i VLLM_ >> reports/phase10/live/environment.txt   # must NOT set VLLM_ENFORCE_STRICT_TOOL_CALLING
```

**Stop rule 0.** If `chat_template_sha256` is not
`cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f`, or vLLM is not
0.10.2, stop. The MASI profile's runtime identity does not match, and the
gateway would only be enabled on an operator assertion that is false.

## 1. Arms

| Arm | What | Client → | Proxy (port, mode) |
|---|---|---|---|
| A | Direct native backend | proxy 8130 | `none` |
| B | LiteLLM 1.111.1 `hosted_vllm/` (ordinary) | LiteLLM → proxy 8131 | `none` |
| C | Baton Phase 8 (`baton_p8`, `tools/gpu_p9/baton_p8_native.yaml`) | 8102 → proxy 8133 | `none` |
| D | Baton Phase 10, MASI off (`baton_p10_masi_off.yaml`) | 8104 → proxy 8136 | `none` |
| E | Baton Phase 10, MASI on (`baton_p10_masi_on.yaml`) | 8105 → proxy 8137 | `none` |
| F | Direct + identical transform (Condition B) | proxy 8138 | `drop_root_ap_false` |
| G | LiteLLM + constraint restored (Condition D, diagnostic) | LiteLLM → proxy 8139 | `restore_root_ap_false --manifest reports/phase9/evidence/q2_pilot_manifest.json` |

```bash
for spec in A:8130:none B:8131:none C:8133:none D:8136:none E:8137:none F:8138:drop_root_ap_false; do
  IFS=: read arm port mode <<< "$spec"
  nohup python3 tools/gpu_p10/schema_edit_proxy.py --port $port --label $arm --mode $mode \
    --upstream http://127.0.0.1:8000 --out reports/phase10/live/captures/$arm.jsonl >/tmp/cap_$arm.log 2>&1 &
done
nohup python3 tools/gpu_p10/schema_edit_proxy.py --port 8139 --label G --mode restore_root_ap_false \
  --manifest reports/phase9/evidence/q2_pilot_manifest.json \
  --upstream http://127.0.0.1:8000 --out reports/phase10/live/captures/G.jsonl >/tmp/cap_G.log 2>&1 &
nohup ./baton_p8  -config tools/gpu_p9/baton_p8_native.yaml   >/tmp/C.log 2>&1 &
nohup ./baton_p10 -config tools/gpu_p10/baton_p10_masi_off.yaml >/tmp/D.log 2>&1 &
nohup ./baton_p10 -config tools/gpu_p10/baton_p10_masi_on.yaml  >/tmp/E.log 2>&1 &
```

Build `baton_p10` from the frozen candidate (see `reports/phase10/evidence/candidate_manifest.json`).

## 2. Order and stop rules

Use the harness in `benchmarks/claude_harness/qual2/agent_runner.py` with the
Phase 9 decoding settings (temperature 0, seed 123, max_tokens 1024, native
tools, non-streaming).

1. **Smoke (1 task, all arms).** Confirm captures: E's first-turn request must
   equal A's with exactly three root `additionalProperties:false` members
   removed, and F's must be semantically equal to E's. Use
   `reports/phase10/evidence/scripts/diff_arms.py`. **Stop if not.**
2. **Partition A (36 tasks), all seven arms.** This is the causal test.
3. **Partitions C (60) and E (40), arms A, D, E, F.**
4. **Partition F (60), arms D and E only**, after
   `reports/phase10/evidence/frozen_hypotheses.json` is committed and hashed.
   Do not open F before that.
5. Partition B is for debugging only; never cite it.

**Stop rule 1.** If D and C differ on partition A by more than one task, stop.
Phase 10 with MASI off must behave like Phase 8.

**Stop rule 2.** If any E capture shows a delivered tool call that violates the
original schema, stop. That is a correctness failure, not a model effect.

## 3. Analysis

- Paired per task, by arm, per partition: success, verifier class, turns,
  model calls, prompt and completion tokens, wall time, first-turn argument
  class (`real_nl` / `literal_bs_n` / none) via
  `reports/phase10/evidence/scripts/order_and_outputs.py`.
- Report wins, losses and ties, and the exact McNemar p-value, with
  Clopper–Pearson 95% intervals per arm.
- Efficiency: (all tokens, model calls, tool calls, wall time over all
  attempts, failures included) divided by verified successes.

## 4. Resource estimate

Phase 9 took ≈24 s of wall time per arm for 16 tasks on an RTX 4000 Ada
(≈1.5 s per task). This plan is about 36×7 + 100×4 + 60×2 = 772 task-runs, so
roughly 20–40 minutes of inference plus about 30 minutes of setup.
**Budget: 2 GPU-hours on the same GPU class**, with a hard stop at 3.
No hosted API credits are needed.
