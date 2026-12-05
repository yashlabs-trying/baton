# Agent correctness — Phase B live causal A–F qualification

Live run, 2026-12-05, single RunPod pod (RTX 2000 Ada 16 GB), vLLM 0.34.0,
Qwen2.5-7B-Instruct-AWQ, Hermes tool parser, prefix caching on, 16k context.
Raw rows (with transcripts): `raw/phaseB_rows_verified.jsonl.gz`; summary:
`raw/phaseB_summary.json`; task workspaces: `raw/phaseB_workspaces_unverified_from_pod.tgz`.

## Design (frozen in `reports/ascension/08_…` §3, executed unchanged)

| Arm | Definition |
|---|---|
| A | Direct vLLM |
| B | LiteLLM 1.112.1 → vLLM |
| C | Baton transparent (`tool_argument_repair` off) |
| D | Baton + `tool_argument_repair {tools: [write_file], fields: [content]}` (narrowed rules, commit 06e71d6) |
| E | Direct + the same repair applied client-side (escapereplay, same binary rules) |
| F | Direct + `parallel_tool_calls=false` |
| S2 (supplemental) | Baton transparent + `parallel_tool_calls=false` |

The brief's arm list differs from the frozen definition (it labels B "Baton
transparent", C "Baton + repair", etc.). As instructed, the frozen definitions
were kept and the difference is recorded here. The brief's "Baton + tool
selection" arm was **not** added to Phase B: the agent tasks declare 3 tools and
`tool_catalog` only engages at `min_tools ≥ 20` (config validation enforces it),
so the arm would be byte-identical to C. Tool selection is qualified live in
Phase E instead (`TOOL_SELECTION.md`). The brief's "Baton + sequential tool-call
policy" is S2.

- Tasks: the original 20 (`realwork20.json`) + 10 fresh controls
  (`fresh_controls10.json`, sha256 70dd9005…, frozen before this run).
- Order: cyclic Latin square per task, shifted per repetition; 2 repetitions.
  The two repetitions ran concurrently (two driver processes) to fit the GPU
  window. Each request therefore shared the GPU batch with at most one other
  request; temperature 0 and seed 123 were used, but batch composition makes
  vLLM outputs not bit-reproducible (observed: some workspaces differ byte-wise
  between arms on tasks where no repair fired; outcomes never differed).
- Verification: the unmodified `verifier.py` + bubblewrap sandbox. The pod does
  not permit user namespaces (`bwrap: No permissions to create new namespace`),
  so the driver ran the agent loop on the pod with verification deferred, kept
  every workspace, and the workspaces were verified afterwards in a host where
  the sandbox preflight passes. No generated code was executed on the pod.

## Results

| Arm | Verified success (2 reps × 30) | Wilson 95% | Original 20 | Fresh 10 | Paired vs A (W/L/T) | Tokens / success | Gateway-originated errors |
|---|---|---|---|---|---|---|---|
| A Direct | 20/60 (33.3%) | 22.7–45.9% | 16/40 | 4/20 | — | 4156 | 0 |
| B LiteLLM | 20/60 (33.3%) | 22.7–45.9% | 16/40 | 4/20 | 0/0/60 | 4190 | 0 |
| C Baton transparent | 20/60 (33.3%) | 22.7–45.9% | 16/40 | 4/20 | 0/0/60 | 3764 | 3 |
| **D Baton + repair** | **32/60 (53.3%)** | 40.9–65.4% | 24/40 | 8/20 | **12/0/48** | **2389** | 6 |
| E Direct + client repair | 32/60 (53.3%) | 40.9–65.4% | 24/40 | 8/20 | 12/0/48 | 2592 | 0 |
| F Direct + sequential | 22/60 (36.7%) | 25.6–49.3% | 16/40 | 6/20 | 2/0/58 | 3331 | 0 |
| S2 Baton + sequential | 22/60 (36.7%) | 25.6–49.3% | 16/40 | 6/20 | 2/0/58 | 3328 | 0 |

Both repetitions gave identical per-task outcomes for every arm (each arm: rep1
= rep2). Because of that, the 12 D-vs-A wins are 6 distinct tasks × 2, and the
conservative test is on 6 discordant tasks: exact two-sided sign test p = 0.031.
Treating the 60 runs as independent would overstate the evidence.

### Per task (P = pass, F = fail; rep1 rep2)

| Task | A | B | C | D | E | F | S2 | Failure cause in A |
|---|---|---|---|---|---|---|---|---|
| q2_create_001..004 | FF | FF | FF | **PP** | **PP** | FF | FF | double-escaped `\\n` in `write_file.content` → SyntaxError |
| f3_multi_006 | FF | FF | FF | **PP** | **PP** | FF | FF | same signature (3 escapes) |
| f3_plain_010 | FF | FF | FF | **PP** | **PP** | FF | FF | same signature |
| f3_winpath_005 | FF | FF | FF | FF | FF | **PP** | **PP** | model answered without calling `write_file` |
| f3_escape_str_001, f3_regex_003 | FF | all F | | | | | | double escape **plus** intentional escapes inside quotes — repair abstains by design |
| f3_escape_len_002, f3_fix_009 | FF | all F | | | | | | model escaping logic wrong (not a transport defect) |
| f3_json_004 | FF | all F | | | | | | no tool call |
| q2_config_081..084 | FF | all F | | | | | | model omitted required key `name` |
| q2_data_096, 098 | FF | all F | | | | | | arithmetic error |
| q2_sequential_126, 127 | FF | all F | | | | | | model wrote Python-dict syntax (`{'k': 'v'}`) into a `.json` file |
| q2_data_097/099, q2_fix_051..054, q2_parallel_111/112, f3_docs_008, f3_js_007 | PP | all P | | | | | | — |

## Pre-registered promotion rule for D

| Criterion | Required | Observed |
|---|---|---|
| Create-task wins, rep 1 | ≥ 3 of 4 | 4 of 4 |
| Create-task wins, rep 2 | ≥ 3 of 4 | 4 of 4 |
| Tasks A passes that D loses | 0 | 0 |
| Incorrect repairs on fresh controls | 0 | 0 (4 activations, all on f3_multi_006 / f3_plain_010, both then verified correct; the five negative controls with intentional escapes had 0 activations, and their D workspaces match A or differ only where no repair fired) |

**Result: the rule is met.** `tool_argument_repair` for `write_file.content` is
qualified *for this model and runtime only* (Qwen2.5-7B-Instruct-AWQ, vLLM
0.34.0, Hermes parser). It stays **off by default**: Phase C shows residual
false repairs on single-line content (see `ESCAPE_REPAIR_SAFETY.md`).

D and E are outcome-identical (same 12 wins, same 12 activations), which
confirms the effect is the repair rule itself, not anything else in Baton's
path. Baton's contribution is placement (no client change), not a different
algorithm.

## Gateway behaviour that differs from Direct

1. **Undeclared-tool calls become a terminal HTTP 502 in Baton.** In
   q2_fix_051/052 the model called tools that were never declared
   (`import_module`, and `run_function` once in q2_create_003). Direct and
   LiteLLM pass such calls to the client (the harness answers "ERROR: unknown
   tool" and the loop continues). Baton strict mode rejects the response with
   `502 {"code":"unknown_tool"}` and the agent loop ends. In this run it cost no
   task (the file was already written each time), but it is a real behavioural
   difference: 3 events in C, 6 in D, 0 in A/B/E. Classified **Baton (policy
   design)**, severity P1 — see `FAILURE_ROOT_CAUSES.md`.
2. With `parallel_tool_calls=false` neither F nor S2 produced an undeclared call
   or a 502; S2 equals F task-for-task, so Baton forwards the parameter
   faithfully.
3. C used 9% fewer tokens than A only because the three 502s ended loops early.
   That is not an efficiency win and is not claimed as one.
