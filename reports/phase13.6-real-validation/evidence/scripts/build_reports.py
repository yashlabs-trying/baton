#!/usr/bin/env python3
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]
OUT = ROOT / "reports/phase13.6-real-validation"
EV = OUT / "evidence"
S = json.loads((EV / "competitive_scorecard.json").read_text())
M = S["main_gpu_27"]
H = S["historical_16"]
P = json.loads((EV / "paired_comparisons.json").read_text())
COST = json.loads((EV / "actual_cost_accounting.json").read_text())
CACHE = S["cache"]
PERF = S["performance"]
HOST = S["hosted"]


def row(name, s):
    return f"| {name} | {s['success']}/{s['tasks']} ({s['success_rate']*100:.1f}%) | {s['prompt_tokens']}+{s['completion_tokens']} | {(s['prompt_tokens']/s['success']):.1f} | {s['turns']} | {s['tool_calls']} | {s['wall_s']:.1f} | {s['gateway_errors']} |"


def table(title, data):
    lines = [f"### {title}", "", "| Arm | Success | Tokens in+out | Tokens/success | Turns | Tool calls | Wall s | Gateway errors |", "|---|---:|---:|---:|---:|---:|---:|---:|"]
    for k, v in data.items():
        lines.append(row(k, v))
    return "\n".join(lines)


R = {}
R["00_EXECUTIVE_VERDICT.md"] = f"""# Phase 13.6 executive verdict

**Measured verdict: historical causal advantage preserved; no fresh-task intelligence advantage demonstrated; gateway performance mixed; external tools blocked; not championship-ready.**

- Integrated Phases 13 and 13.5 into `baton-phase13.5-integrated` at `4672f65`; production source matched the supplied Phase 13.5 tree. Only the expected Phase 12 reports and two executable-mode differences remained.
- Added and committed one isolated P0 correctness fix before measurement: `propertyNames` enforcement (`877907f`). The bug was reproduced: four negative fixtures were accepted before the fix and rejected after it.
- Real GPU: RTX A4000 16 GB, driver 595.112.07, CUDA 13.2, vLLM 0.10.2, Qwen2.5-7B-Instruct-AWQ, Hermes, 16,384 context, native prefix caching. Chat-template SHA-256 matched the registered profile exactly.
- Historical 16-task partition: Direct **1/16**, LiteLLM **1/16**, Baton-off **1/16**, Baton MASI **15/16**. This is a large, reproduced causal effect of the model-facing schema transformation, not gateway overhead alone.
- Fresh 27-task matched block: Direct **10/27**, LiteLLM **10/27**, Baton MASI **7/27**, Baton-off **8/27**. Baton had 4 direct-only losses and only 1 Baton-only win. This is a negative fresh-task result. Two Baton runs hit a 502 `backend_unreachable`/EOF; four did in the Baton-off run.
- Hosted AICredits: only two model families completed. Gemini was 3/4 for all arms. Mistral was Direct 4/4, Baton 4/4, LiteLLM 3/4. Actual hosted spend was **INR 1.317184**.
- Cache: all arms issued 1,187-1,193 prompt tokens on the probe; every arm hit 1,184 cached tokens on repeat. Baton warm latency was 920 ms vs Direct 537 ms and LiteLLM 2,216 ms in the measured cell.
- Gateway: at 64-way concurrency, Direct 682/596/227 rps and Baton 608/483/182 rps for 1 KiB/100 KiB/1 MiB; one-worker LiteLLM 62/59/44 rps. Baton's p95 was higher than Direct's.
- Composio: **BLOCKED**. No Composio API key or connected account was supplied in this phase; zero real application workflows executed.
- Multireplica telemetry, live memory-admission head-of-line blocking, direct-transformed MASI control and the full schema oracle were not completed. These are explicit gaps, not passes.
- GPU services stopped at **05:33:19 UTC** after about **55 minutes**; memory returned to 1 MiB. **Pod termination is not confirmed.**

**Do not initiate the 12-hour championship.**
"""

R["01_INTEGRATION_AND_CANDIDATE_IDENTITY.md"] = """# Integration and candidate identity

## Verified inputs
- Phase 13.5 bundle SHA-256: `19f2e37397542b06c0e2d8a38620589a30ca722b3114a68b2452fadc8f11fa64`
- Phase 13.5 patches SHA-256: `5c484149fd427c5402d9d9bf1b2da5956cc6e2c5c49a7bf195f7378f62ae0588`
- Phase 13.5 reports SHA-256: `ae2c14a21664839117e943b91c8a87b005e737ac36db6eb87b06c9080a2a48ae`
- `PACKAGE_README` SHA-256: `475ce764154379b0fddd104064b8a721ba4614ba53b61c806b71fb894df7fd8b`
- Phase 13 bundle / patches / reports: `c659a84a...fd6bc`, `abf18dae...946bf`, `e7cdbb08...ce5e9`.
- Phase 13.5 branch head `87a660d`; expected tree `b467c8756ecd4116acd4c310bd7c685d5147a6d0`.
- Integrated branch `qualification/phase13.6-real-agent-validation`, base `4672f65`. Production source matches the supplied tree; 53/53 supplied report files were byte-identical.
- The exported snapshot had no original Git ancestry, so it was reproduced from the supplied commits rather than merging unrelated histories. The same implementation was not applied twice.
- P0 fix commit: `877907f` — enforce `propertyNames` on every object key, including `pattern`, length, and boolean-schema cases.

## Build and tests
- `go build ./...`: pass.
- `go vet ./...`: clean.
- `go mod verify`: all modules verified; original dependencies retained; no new production dependency.
- Native Windows `go test ./...` was blocked by host Application Control on generated test executables, not by a test failure. Linux cross-compiled targeted tests passed:
  - `propertyNames` positive/negative fixtures: pass.
  - gateway cancellation, FIFO admission, regeneration guard: pass.
- Full race testing was not possible in this environment (`-race` requires cgo; Windows Go had no usable cgo toolchain). This is a verification gap, not a demonstrated pass.

## Candidate
Measured binary: `bin/baton_p13.6_linux_amd64`, profile `qwen2.5-7b-instruct-awq`, MASI profile `qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false`. The model revision itself was not pinned; the chat template digest matched `cd8e9439...527f`.
"""

R["02_EXPERIMENTAL_FAIRNESS_AND_RESOURCES.md"] = f"""# Experimental fairness and resources

- Same runner, system prompt, original tool schemas, tool executor, workspace reset, temperature 0, seed 136, output budget and max turns for all primary arms.
- Order was Direct, LiteLLM, Baton-off, Baton-MASI. Native prefix cache was not cleared between arms; cache totals are reported rather than credited to Baton.
- Fresh execution block: **27/100** definitions (12 coding, 6 data, 3 tool-calling, 3 research, 3 long-context). The remaining 73 definitions, including 15 enterprise/Composio tasks, are frozen but not executed.
- Historical validation: the supplied 16-task Phase 10.7 manifest, identical to the earlier causal partition.
- Model: one runtime/revision, Qwen2.5-7B-Instruct-AWQ. Hosted: Gemini 3.1 Flash Lite and Ministral 3B; Qwen 3.5 9B timed out and was excluded.
- LiteLLM: **1.111.1**, one worker, local OpenAI-compatible proxy. The brief named 1.112.0; it was not available and no attempt is made to call this an exact version match.
- Resources: AICredits usage moved **7.084197 → 8.401381** (actual delta **INR 1.317184**); credits **INR 191.5986**; authorized cap INR 70. No paid Composio tool executed.
- GPU observed from about **04:38 to 05:33 UTC** (55 minutes); provider rental cost is not exposed. Memory returned to 1 MiB after services stopped; termination is not confirmed.
"""

R["03_REAL_GPU_AGENT_RESULTS.md"] = f"""# Real GPU agent results

{table("Fresh 27-task matched block (same model, runner and tools)", M)}

- Direct and LiteLLM produced identical task outcomes (10/27) and nearly identical token counts.
- Baton-MASI 7/27 and Baton-off 8/27 are **not** an improvement. Baton had 4 unique losses to Direct, 1 unique win, 6 both-success and 16 both-failure.
- Two Baton-MASI turns ended with a 502 backend EOF; four Baton-off runs did. This intermittent connection failure is the clearest gateway defect observed.
- The 27-task block is development/calibration, not a sealed holdout. It does show that the model can solve a meaningful portion (37% Direct), unlike the earlier general/escape floors.
- No direct-transformed control was run; MASI is isolated only by Baton-off, not by a direct equivalent transformation.
"""

R["04_DIRECT_VS_LITELLM_VS_BATON.md"] = f"""# Direct vs LiteLLM vs Baton

{table("Historical 16-task causal partition", H)}

- Direct vs Baton-MASI: Baton wins **{P['historical_direct_vs_baton_masi']['b_wins']}**, Direct wins **{P['historical_direct_vs_baton_masi']['a_wins']}**, both-success **{P['historical_direct_vs_baton_masi']['both_success']}**, both-failure **{P['historical_direct_vs_baton_masi']['both_failure']}**.
- LiteLLM vs Baton-MASI: Baton wins **{P['historical_litellm_vs_baton_masi']['b_wins']}**, LiteLLM wins **{P['historical_litellm_vs_baton_masi']['a_wins']}**.
- Baton-off vs Baton-MASI: Baton wins **{P['historical_baton_off_vs_baton_masi']['b_wins']}**, Baton-off wins **{P['historical_baton_off_vs_baton_masi']['a_wins']}**.
- The historical effect is reproducible on the fully integrated candidate and is caused by the MASI schema representation, because Baton-off and both non-MASI paths fail the same literal-escaping task family.
- On the fresh block the direction reverses: Direct/LiteLLM 10/27 vs Baton 7/27. The historical effect is real but **does not generalize** to the tested fresh set.
- LiteLLM's task outputs were byte-for-byte equivalent to Direct on this runner; no LiteLLM-specific intelligence effect was observed.
"""

R["05_MULTI_MODEL_HOSTED_RESULTS.md"] = """# Multi-model hosted results

Only two model families completed; this is a compatibility sample, not a 6-10 model ranking.

| Model | Arm | Verified tasks | Tokens in+out | Cached tokens | Wall s |
|---|---|---:|---:|---:|---:|
| Gemini 3.1 Flash Lite | Direct | 3/4 | 9,385+879 | 0 | 23.09 |
| Gemini 3.1 Flash Lite | LiteLLM | 3/4 | 9,385+879 | 0 | 22.56 |
| Gemini 3.1 Flash Lite | Baton | 3/4 | 9,385+879 | 0 | 21.58 |
| Ministral 3B | Direct | 4/4 | 10,071+882 | 7,296 | 13.73 |
| Ministral 3B | LiteLLM | 3/4 | 12,147+1,238 | 10,496 | 19.38 |
| Ministral 3B | Baton | 4/4 | 9,028+902 | 7,936 | 13.79 |

- Gemini's `r01` research task failed in every arm with a non-JSON answer; this is a model/format failure, not a gateway difference.
- On Ministral, Baton matched Direct success with 10.4% fewer total tokens and 25.7% fewer than LiteLLM, but this is four tasks only.
- Qwen 3.5 9B requests timed out on both Direct and LiteLLM and returned 502 through Baton; excluded from comparison. Other families were not tested.
- Hosted spend: **INR 1.317184** actual account delta. Direct model names had to match AICredits upstream names; Baton routes used the same names. AICredits-mediated success is not direct-provider integration proof.
"""

R["06_REAL_COMPOSIO_WORKFLOWS.md"] = """# Real Composio workflows

**BLOCKED.**

- No Composio API key and no connected account were supplied in this phase. The requested `npx skills add` command installs a skill, not an authorized account connection.
- Therefore 0 toolkits were executed, 0 application reads occurred, 0 MCP sessions were established, and 0 external workflows succeeded.
- No catalog retrieval is counted as execution. No result was fabricated.
- This repeats the Phase 12 blocker. User action required: authorize dedicated read-only GitHub and Google Sheets/Drive test accounts, then rerun the frozen enterprise definitions.
"""

R["07_TOOL_CALLING_AND_SCHEMA_VALIDATION.md"] = f"""# Tool calling and schema validation

- Fresh tool-call arm results: Direct {M['direct']['success']}/27, LiteLLM {M['litellm']['success']}/27, Baton-MASI {M['baton_masi']['success']}/27. The three explicit lookup tasks were 1/3 Direct, 1/3 LiteLLM and 0/3 Baton; Baton stopped after the lookup in all three and never wrote the required final artifact.
- Hosted tool probe: all successful arms selected `lookup_record` with key `K00`; no argument-escaping difference appeared in that smoke.
- **propertyNames:** the bug was confirmed before the fix; four negative fixtures (pattern, length, false schema, nested value) were accepted by the old validator. After the fix all four agree with the independent expected verdict. The supplied Phase 13.5 report identified 25 propertyNames schemas.
- The full 188,321-instance oracle was not rerun: the package contains its summary and ECMA instances but not the source schema corpus, so the Go oracle test skipped with `oracle inputs not set`. This is a gap, not a pass.
- `additionalProperties`, nullable and local pointer behavior were not changed in this campaign.
"""

R["08_MASI_AND_MODEL_INTELLIGENCE.md"] = f"""# MASI and model intelligence

- Production MASI profile was enabled without a workaround; runtime declaration matched vLLM 0.10.2 + Hermes and the model profile ID. The template SHA-256 matched exactly.
- Historical result: Baton-MASI **15/16**; Direct **1/16**; LiteLLM **1/16**; Baton-off **1/16**. The integrated candidate therefore preserves the historical causal finding.
- MASI changed the effective model-facing request (one fewer prompt token in simple probes; root `additionalProperties:false` representation). The exact direct-transformed equivalent was not run.
- Fresh result: MASI **7/27**, Baton-off **8/27**, Direct **10/27**. No fresh intelligence gain; one MASI-specific regression (c02/c09/c10) and a tool-continuation regression appeared.
- Model failures dominate: 13/15 historical Direct failures were literal-escaping/import failures; fresh failures were mostly missing final artifacts, Python-style JSON, or wrong values. These are model limitations unless the gateway changed the effective request.
"""

R["09_CACHE_AND_BACKEND_AWARENESS.md"] = f"""# Cache and backend awareness

- Every arm preserved the native vLLM prefix: 1,187-1,193 queried tokens, 1,184 cache-hit tokens on the repeated request.
- Latency in the measured cache cell: Direct cold/warm **2,341/537 ms**; LiteLLM **3,913/2,216 ms**; Baton **5,378/920 ms**. Baton's warm path was faster than LiteLLM but slower than Direct; its cold path was slowest.
- Earlier 2,730-token probe: Direct 5,597→643 ms; Baton 1,823→274 ms; usage objects reported cached_tokens=0, so the vLLM metrics deltas are the actual evidence.
- vLLM `/metrics` exposed running/waiting and prefix-cache counters. Single-backend behavior only.
- Phase 13.5 backend telemetry/expected-completion routing was **NOT TESTED live**. A single backend cannot establish multi-replica routing superiority. No claim is made.
"""

R["10_INFERENCE_TOKEN_AND_COST_EFFICIENCY.md"] = """# Inference token and cost efficiency

| Workload | Arm | Success | Tokens/success | Cost/success |
|---|---|---:|---:|---:|
| Historical 16 | Direct | 1/16 | 10,455 | GPU rental not attributable |
| Historical 16 | Baton-MASI | 15/16 | 704 | GPU rental not attributable |
| Fresh 27 | Direct | 10/27 | 7,987.5 | GPU rental not attributable |
| Fresh 27 | Baton-MASI | 7/27 | 10,091 | GPU rental not attributable |
| Hosted 8 tasks | Direct | 7/8 | 2,763 | aggregate only |
| Hosted 8 tasks | LiteLLM | 6/8 | 3,772 | aggregate only |
| Hosted 8 tasks | Baton | 7/8 | 2,648 | aggregate only |

- Historical economics are strong because the success rate changes from 1/16 to 15/16; this is not a fair estimate for arbitrary tasks.
- Fresh economics are worse for Baton: more completion tokens and fewer successes.
- Hosted actual expenditure was INR 1.317184 for all 24 hosted runs; per-arm cost was not separable in the AICredits account. Per-success hosted figures are token efficiency, not billed monetary cost.
- Failed trajectories are included. Undefined metrics are left undefined, never zero.
- GPU rental minutes (55.3) are not GPU compute time; per-task GPU time was not attributable.
"""

R["11_ENTERPRISE_GATEWAY_PERFORMANCE.md"] = """# Enterprise gateway performance

Deterministic Python mock upstream, same host, loopback; 50 sequential + 400 requests at 64 concurrency.

| Payload | Arm | Seq p50 | Seq p95 | RPS at 64 | p95 at 64 |
|---|---:|---:|---:|---:|---:|
| 1 KiB | Direct | 43.98 ms | 44.25 ms | 682.1 | 72.8 ms |
| 1 KiB | Baton | 44.00 ms | 44.91 ms | 607.5 | 133.9 ms |
| 1 KiB | LiteLLM | 56.92 ms | 62.18 ms | 62.1 | 1,046.8 ms |
| 100 KiB | Direct | 43.99 ms | 44.22 ms | 595.8 | 89.0 ms |
| 100 KiB | Baton | 44.05 ms | 47.92 ms | 483.4 | 163.2 ms |
| 100 KiB | LiteLLM | 16.64 ms | 21.07 ms | 59.1 | 1,147.4 ms |
| 1 MiB | Direct | 46.01 ms | 48.11 ms | 226.5 | 223.4 ms |
| 1 MiB | Baton | 51.89 ms | 52.71 ms | 181.5 | 392.3 ms |
| 1 MiB | LiteLLM | 23.89 ms | 25.97 ms | 43.9 | 1,496.7 ms |

- Baton's 1 KiB sequential overhead is close to Direct; at 1 MiB it adds about 6 ms. Concurrency throughput is far above one-worker LiteLLM but below Direct.
- LiteLLM's sequential 1 KiB/100 KiB result is anomalous (keepalive/upstream behavior), so do not treat it as a clean latency ranking.
- 4/8/16-32 MiB, 500/1,000 concurrency, CPU/allocs and RSS were not measured in this campaign. Phase 13 reports preserve earlier performance evidence; this is not a new extreme-scale qualification.
"""

R["12_MEMORY_RELIABILITY_AND_SECURITY.md"] = """# Memory, reliability and security

- Client-disconnect probe: first streamed chunk at 935 ms (Direct) and 642 ms (Baton); after close, `vllm:num_requests_running=0` and `waiting=0`. No lingering GPU work was observed at that instant.
- Gateway unit tests (Linux test binary): client cancellation reaches upstream in **1 ms** streaming and non-streaming; FIFO admission, bounds and regeneration guard pass.
- **Concern C (FIFO head-of-line):** live mixed-workload admission was not rerun in this campaign. Prior local evidence showed 1 MiB requests can wait behind large requests; medium-request p99 must be measured before redesign. No architecture change was made.
- **Concern B (regeneration determinism):** the suppression unit test passes. Live G5 was not run; temperature 0 + seed is not treated as a universal determinism guarantee. Keep experimental.
- Security: generated code ran only in the WSL Bubblewrap sandbox; tools had no credentials; no generated code inherited AICredits/Composio/SSH secrets. The GPU pod did not support the sandbox; inference and code execution were separated.
- Reliability defect: intermittent Baton 502 `backend_unreachable`/EOF occurred on 6 fresh runs and 1 historical run. Direct/LiteLLM did not show it. This is a confirmed gateway reliability weakness.
- Pod termination: **NOT CONFIRMED**. Services are stopped and GPU memory is 1 MiB, but billing may continue until the user terminates the instance.
"""

R["13_COMPLETE_FAILURE_ROOT_CAUSE_ANALYSIS.md"] = """# Complete failure root-cause analysis

## Fresh 27-task block
- **Baton gateway (CONFIRMED):** 502 `backend_unreachable`, upstream EOF. Affected c01 and r03 in Baton-MASI; c01, c09, d06 and t01 in Baton-off. Likely stale keepalive/closed upstream connection; no retry before generation. Earliest divergence: provider/backend selection, before model generation. This is not a model failure.
- **Model final-artifact failure (STRONG EVIDENCE):** many failures had a correct or partial tool call but no required output file. Direct/LiteLLM often behaved the same; Baton's tool continuation was worse on t01-t03.
- **Model non-JSON output (STRONG EVIDENCE):** Python dicts, plain prose, or malformed JSON in answer.json/log tasks. This is model behavior, not gateway validation.
- **Verifier/contract issue:** d06's original verifier expected an object while the task's initial data was a list; corrected before the final comparative run. r02 expected a string while the task allowed a number; corrected before the final run. Both were development-task defects, not Baton effects.
- **Schema/correctness:** propertyNames was unenforced before the P0 fix; four negative fixtures were false accepts. Fixed before comparative measurement; full oracle remains a gap.
- **External authorization:** Composio has no key/account; all enterprise results are BLOCKED, not failures of Baton.
- **Operational:** full Windows test execution was blocked by Application Control; race was blocked by cgo. These are verification-environment failures.
"""

R["14_TOP_20_OPTIMIZATION_OPPORTUNITIES.md"] = """# Top 20 optimization opportunities

The machine-readable ranked list is `evidence/optimization_register.json`.

1. **P0** Retry/refresh stale upstream connections so Baton does not return 502 EOF (confirmed 6 fresh + 1 historical).
2. **P1** Run a sealed 48-task calibrated holdout; the fresh 27-task development block does not generalize MASI.
3. **P1** Fix Baton tool continuation after a successful lookup (t01-t03 stopped before final artifact).
4. **P1** Rerun the full 188k propertyNames/validator oracle with the source corpus.
5. **P1** Measure FIFO admission head-of-line with small/medium/large live requests.
6. **P1** Pin and verify LiteLLM 1.112.0 (available version was 1.111.1).
7. **P1** Add GPT, Qwen and DeepSeek hosted agent families; Qwen 3.5 9B timed out here.
8. **P1** Add a direct-transformed MASI control, not only Baton-off.
9. **P2** Authorize read-only Composio GitHub/Sheets accounts and run the frozen enterprise tasks.
10. **P2** Test backend telemetry/restart/expected-completion with two replicas.
11. **P2** Use multi-worker LiteLLM and controlled keepalive before comparing gateway throughput.
12. **P2** Run 500/1,000 mixed concurrency and soak.
13. **P2** Run live regeneration-suppression recovery matrix.
14. **P2** Run race tests in Linux CI.
15. **P2** Pin the Qwen weight revision.
16. **P2** Freeze a true sealed holdout separate from development.
17. **P3** Reduce Baton cold-cache latency (5.38 s vs 2.34 s Direct in one cell).
18. **P3** Resolve LiteLLM 1 KiB sequential anomaly with identical HTTP connection policy.
19. **P3** Add an MCP shared-executor smoke.
20. **P3** Measure process RSS/allocation under live memory admission.
"""

R["15_FINAL_CHAMPIONSHIP_READINESS.md"] = """# Final championship readiness

**NOT READY.**

Required before a 12-hour championship:
1. Fix the confirmed Baton 502 stale-upstream EOF failure and prove bounded recovery.
2. Run a sealed, calibrated 48-task holdout; the fresh development block shows no MASI gain.
3. Add direct-transformed, LiteLLM-transformed and full multi-model controls.
4. Rerun the complete schema oracle and resolve propertyNames/anyOf/additionalProperties coverage.
5. Measure live FIFO admission head-of-line and medium-request p99.
6. Connect authorized read-only Composio accounts and execute real external workflows.
7. Test two-replica telemetry/cache routing and restart detection.
8. Run 500/1,000 concurrency, soak, memory and race qualification in Linux CI.
9. Pin model weights and verify LiteLLM 1.112.0 exactly.
10. Account for GPU billing/termination and preserve a sealed holdout.

The only championship-grade claim from this phase is narrow: on the historical Qwen partition, the integrated Baton MASI candidate reproduces **15/16** vs **1/16** for Direct, LiteLLM and Baton-off, with matched inputs. The fresh-task result is negative, the gateway has a real retry defect, and external tools are blocked.
"""

for name, text in R.items():
    (OUT / name).write_text(text.strip() + "\n", encoding="utf-8", newline="\n")
print("reports", len(R))
