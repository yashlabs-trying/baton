# 01 — Complete failure forensics

**Status:** complete for historical evidence. Evidence files: `evidence/historical_failure_forensics.jsonl` (1,791 rows), `taxonomy_summary.json`, `taxonomy_dedup.json`, `offline_experiment_results.json` (OX07–OX10). Tool: `tools/intelligence_lab/taxonomy.py`.

## 1. Reliability precondition: replay could duplicate inference

**Question.** Could Baton's stale-connection replay re-send a request that the backend had already started executing?

**Reproducer.** `internal/backend/lab_replay_safety_test.go`, `TestLabReplayCanDuplicateExecution`:
- Request 2 runs on a reused connection.
- The server reads the full body, counts one execution, sleeps 20 ms and closes the connection without sending a header.

**Result.**
- With 13.7's default (one stale replay), the backend counted **2 executions for 1 client request**.
- A fast EOF does not prove that inference never started.

**Fix (`9846f62`).** This is the smallest change that removes the problem:
- `StaleReplays` defaults to 0 and replay is opt-in (`connection_replay: {mode: stale_only}`).
- The default now ends in exactly 1 execution, with `Dispatch = dispatched_unknown` and 1 physical attempt.
- The opt-in path still reproduces the duplicate, which documents the risk.
- `configs/baton.yaml` and the 13.7 arm configs now set `mode: off`. All schema, budget, cancellation, sandbox and runtime-identity tests pass.

## 2. Taxonomy

Every trajectory under `reports/` was classified by the first matching class in this order:
1. success
2. transport or gateway error
3. double-escaped code
4. non-JSON artifact
5. harness or verifier fault
6. stopped
7. wrong value
8. wrong code

Aggregate files that duplicate per-arm files were excluded. That leaves 1,567 trajectories.

| Class | Count | Share of failures |
|---|---:|---:|
| success | 611 | — |
| double_escaped_code | 422 | 44.1% |
| wrong_value | 252 | 26.4% |
| wrong_code | 139 | 14.5% |
| non_json_artifact | 70 | 7.3% |
| stopped_before_artifact | 51 | 5.3% |
| transport_or_gateway_error | 13 | 1.4% |
| stopped_after_tool_error | 6 | 0.6% |
| harness_verifier | 3 | 0.3% |

**Corpus bias.** The qualification3 and GPU-diagnostic suites were built to probe escaping. The 44% share of double-escape failures describes this corpus, not real workloads.

## 3. Priority §14: malformed (non-JSON) generation

**Recovered evidence.** There are 70 non-JSON artifacts:
- 47 in qualification3, all in `q2_sequential`, with the parser error "Expecting property name enclosed in double quotes: char 1";
- 18 in 13.6 fresh runs;
- 4 in GPU diagnostics;
- 1 hosted.

In the 13.6 traces, the model wrote `{'line': 'line 137'}`, a Python literal, through `write_file`. This happened in l01–l03 in **every arm**, Direct and LiteLLM included. There was no `run_python` call beforehand, so the value was not copied from a repr.

Answers to the six §14 questions:

| Question | Answer from the evidence |
|---|---|
| Was a JSON output contract provided? | Only in natural language ("write answer.json with key …"). The artifact is the string field `content` of `write_file`, which has no schema. |
| Did the backend support constrained generation? | Yes. vLLM 0.10.2 has guided decoding, but it can only constrain the tool-call JSON. A free-text `content` string accepts any characters, including `'`. |
| Did gateway compatibility preserve the contract? | Yes. Direct, LiteLLM and Baton-off produced identical literals. |
| Did the harness interpret valid outputs correctly? | Yes. The files really are invalid JSON. The harness did have one separate defect (§5). |
| Would constrained generation have prevented the failure? | Not with the current tool. It would require a typed field such as `write_json(path, value: any)`, so that the tool-call grammar covers the artifact (G6b). |
| Would it preserve semantic correctness? | Offline counterfactual (OX07): **12 of 18** fresh non-JSON artifacts are the correct value written as a Python literal. The other 6 are r01 prose (4) and two MASI-only wrong shapes. |

**Interpretation.**
- Writing JSON inside a JSON string argument requires `\"` escapes. Qwen2.5-7B avoids them by switching to single quotes.
- Doubled escapes in code have the same cause: content that must be serialized inside a JSON string. This is hypothesis O01, which is descriptive only; the causal tests are G6b, O02 and M14a, run live.

## 4. Premature termination

| Measure | Value |
|---|---:|
| Non-transport failures across the 4 fresh arms | 69 |
| Of these, final answers given while the required artifact was missing | 20 |
| Of those 20, cases with turns left in the budget | 16 (t03 ×4, d02 ×3, d03 ×3, d04 ×3, d01, t01, t02) |
| Failures whose last observation was a tool error | 15 (6 `read_file` not found, 9 tracebacks) |

The model stops after a lookup or read and before the write (hypothesis O05). Examples:
- d02 and d03 read a guessed file name, received "ERROR: file not found", and stopped (O08).
- In d04, `run_python` ended with a bare expression, printed nothing, and the model stopped (O13).

## 5. Harness defect found during the lab

**Defect.** The shared sandbox runs `python -I`. Isolated mode ignores `PYTHONDONTWRITEBYTECODE`, so imports write `__pycache__` into the workspace.

**Effect.** A fix that keeps the same file size and is written within the same second loads the stale bytecode. Validating task S_cf01 failed for exactly this reason.

**Fix.**
- The lab executor purges bytecode before `run_python` and before verification.
- No historical failure was attributed to this defect: it needs an edit of identical size within one second.
- The shared sandbox was not changed, to preserve earlier phases. Adding `-B` to the sandbox command line is recommended.

## 6. What is gateway-controllable

| Class | Controllable by | Mechanism |
|---|---|---|
| transport | Level 1 | Done: 13.7 transport fixes plus opt-in replay |
| double-escaped code | Level 1 (recover-mode repair), Level 3 (typed or raw channel) | G7a, O02 |
| non-JSON artifact | Level 2 (literal normalization), Level 3 (typed tool) | M14a, G6b |
| stopped_before_artifact | Level 3 (declared contract), Level 2 (heuristic) | E1a, E1b |
| stopped_after_tool_error | Level 3 (tool executor belongs to the client) | C4a |
| wrong_value, wrong_code | Not by representation; at most by verifier feedback (Level 3, extra inference) | E2a |
