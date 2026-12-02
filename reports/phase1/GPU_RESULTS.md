# Phase 1 — GPU Results (Live)

Date: 2026-11-29. GPU host: RunPod, NVIDIA RTX 2000 Ada, 16 GB VRAM, 251 GB RAM,
50 GB overlay. Engine: vLLM **0.34.0** (source analysis was pinned to commit
`e3844846`; live version differs and is recorded explicitly). Model:
`Qwen/Qwen2.5-7B-Instruct-AWQ` (4-bit, 13.4 GB GPU memory), served with
`--enable-auto-tool-choice --tool-call-parser hermes --max-model-len 8192`.

All conditions used the same 50 executable tasks, tool schemas, system prompt,
turn budget (4), temperature (0.1), and max_tokens (300). Tasks are small
file-editing operations with independent Python verifiers: 10 create-file, 10
fix-function, 10 add-function, 10 config-edit, 10 syntax-fix. They are real
executions but not a SWE-bench-class suite.

## 1. Headline results (7B AWQ)

| Condition | Path | Success | Turns | Tool calls | Wall s | GPU-s / success | Tasks / GPU-h | Mean latency |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| A | direct vLLM, native Hermes parsing | **40/50 (80%)** | 130 | 80 | 86.8 | 2.17 | 1,658 | 663 ms |
| A rerun | same | **40/50 (80%)** | 130 | 80 | 85.6 | 2.14 | 1,683 | 653 ms |
| B | direct vLLM, `tool_choice=required` first turn | **39/50 (78%)** | 130 | 80 | 87.8 | 2.25 | 1,598 | 671 ms |
| F | Baton native path (strict) | **40/50 (80%)** | 130 | 80 | 86.6 | 2.17 | 1,662 | 662 ms |
| E | Baton raw path (gateway renderer + parser + validation) | **47/50 (94%)** | 147 | 97 | 107.5 | 2.29 | 1,575 | 720 ms |
| E rerun | same | **47/50 (94%)** | 147 | 97 | 106.5 | 2.27 | 1,589 | 720 ms |

A and E were repeated and produced identical success/turn/call counts. No gateway-
delivered tool call failed JSON parsing or schema validation in any condition.

## 2. Failure analysis (important)

The entire A-vs-E difference is in the ten `addfn` tasks (read a file, add a
function, preserve existing code):

- Native A: **0/10** addfn tasks passed.
- Raw E: **7/10** addfn tasks passed; 3/10 failed with explicit R5 errors.
- All other 40 tasks passed in both conditions.

Transcript inspection (`reports/phase1/debug_A_addfn.json`,
`reports/phase1/debug_E_addfn.json`):

- On turn 2, native vLLM generated a tool call whose `arguments` contained a
  **Python single-quoted string**, e.g. `'def base():...'`. That is invalid JSON.
  vLLM's Hermes parser did not extract it; the response was returned as plain
  `content` with `finish_reason: "stop"`. The agent then stopped, and the task
  failed. This happened in 10/10 native addfn tasks.
- Baton never delivered that malformed call. In 3/10 cases it returned a typed
  R5 error; no unvalidated call was exposed.
- In 7/10 cases the raw path's generation was a different valid call sequence
  (e.g., read again, then a valid write) and the task passed.

Byte-level comparison of the rendered prompt for a representative addfn turn
(harness system prompt, assistant tool call, tool result) shows the native vLLM
prompt and the Baton-rendered prompt are **identical** (1,479 bytes each). The
observed divergence at the same prompt is therefore an endpoint/model behavior
difference, not a prompt-rendering difference. We do **not** claim that the full
7-task delta is caused by Baton's validation; the malformed-output detection is
demonstrated, but the divergent generation mechanism needs further isolation
(possible candidates: sampling/seed state, chat-vs-completions pipeline details).

## 3. Small-model control (Qwen2.5-0.5B)

| Condition | Success | Turns | Tool calls | Wall s | Mean latency |
|---|---:|---:|---:|---:|---:|
| A direct | 12/50 (24%) | 87 | 64 | 26.8 | 301 ms |
| B constrained first turn | 10/50 (20%) | 100 | 50 | 20.7 | 201 ms |
| F gateway native | 12/50 (24%) | 89 | 68 | 30.2 | 333 ms |

On the 0.5B model, gateway task success equals direct success; the gateway adds
~30 ms mean latency and 2 extra turns over the whole run. This is a negative
result for task benefit and is reported as such: when native generation is
already clean, the gateway should be near pass-through, not an improvement.

## 4. Gateway overhead on real GPU (controlled)

300 paired requests per mode, `max_tokens=1`, same prompt, interleaved:

| Mode | Direct p95 | Gateway p95 | p95 delta | Mean delta |
|---|---:|---:|---:|---:|
| non-stream, no tools | 33.10 ms | 33.64 ms | **+0.54 ms** | +0.39 ms |
| non-stream, tools | 38.82 ms | 39.43 ms | **+0.61 ms** | +0.62 ms |
| streaming TTFT, no tools | 33.59 ms | 34.57 ms | **+0.98 ms** | +0.89 ms |
| streaming TTFT, tools | 39.12 ms | 40.18 ms | **+1.06 ms** | +0.79 ms |

The <2 ms p95 overhead target is met on a real vLLM GPU for these small requests,
including streaming TTFT. Tool calls are still buffered until validated in strict
mode; this test's tool requests did not produce a committed call (max_tokens=1).

## 5. Accounting

- GPU-seconds are wall-clock seconds × 1 GPU, serial requests. No price is assumed.
- `tasks_per_gpu_hour` extrapolates from these very short tasks; it is not a
  production throughput claim.
- Prompt/completion tokens are reported for native conditions (vLLM usage). The
  raw `/v1/completions` path did not report usage, so E token counts are 0; this is
  a backend capability limitation, not an estimate.
- No paid GPU rental was initiated by this work; the user supplied the pod.

## 6. What remains unmeasured

- SGLang and SGLang Model Gateway reference conditions.
- A second GPU / multi-replica cache-aware routing.
- A SWE-bench-class 50-task suite and human/verified task semantics.
- Root-cause isolation of the native-vs-raw generation divergence.
- Cost per successful task (requires a GPU price; GPU-seconds are provided).
