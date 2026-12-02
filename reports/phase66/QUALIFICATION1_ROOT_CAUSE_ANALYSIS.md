# Qualification 1 root-cause analysis

Source: frozen Qualification 1 evidence under
`C:\Users\yashs\baton-qual1\reports\qualification1\` (not modified).

## Results

| Arm | Success | Rate | Time/success |
|---|---:|---:|---:|
| Direct native | 44/90 | 48.9% | 6.57 s |
| LiteLLM native | 41/90 | 45.6% | 6.86 s |
| Baton native | 44/90 | 48.9% | 6.43 s |
| Baton raw no-repair | 67/90 | 74.4% | 4.58 s |
| Baton raw deterministic | 67/90 | 74.4% | 4.57 s |

Baton native exactly matches direct (0 wins, 0 losses, 90 ties, McNemar p=1.0).
The raw configuration wins 23 tasks and loses 0 against native (p=2.4e-7), but
uses a different generation/parsing path and had no direct raw baseline.

## Raw-only task set

23 tasks: `add_021..035` (15), `config_046..055` (10), `sequential_081..083`
(3). All are multi-turn tasks that require reading an existing file/config and
then writing a modified version. There are no native-only wins. Full matrix:
`qualification1_attribution.json`.

## Failure categories across arms

| Category | Direct | LiteLLM | Baton native | Baton raw |
|---|---:|---:|---:|---:|
| Model literal `\n` encoding | 12 | 12 | 10 | 10 |
| Missing target function | 15 | 15 | 15 | 0 |
| Missing file | 8 | 10 | 8 | 0 |
| Invalid JSON output | 1 | 3 | 1 | 1 |
| Gateway error (undeclared tool) | 0 | 0 | 2 | 2 |
| Gateway error (truncated raw call) | 0 | 0 | 0 | 5 |
| Wrong type / other verifier | 10 | 9 | 10 | 5 |

The two native gateway errors are safe rejections; direct failed the same tasks.
Five raw context errors are truncated calls on context tasks that all arms failed.

## Context tasks

All five context tasks completed in **1 turn with 0 tool calls**, with prompt
tokens 323 (native) / 308 (LiteLLM), against a 32,768 context limit. They are not
context-overflow failures. Raw produced five truncated tool calls. This is a
task/model behavior, not an input-window problem; details in
`CONTEXT_FAILURE_ANALYSIS.md`.

## Run-integrity incident

The first GPU attempt accidentally had two runs concurrently and a token mismatch
(`gputest` vs `sk-bench-1234`). Those results are preserved as
`run_full_contaminated` and excluded. The clean run is authoritative. The Q1
runner did not persist transcripts, so exact native/raw model outputs for the 23
tasks cannot be replayed; this is a Q1 instrumentation defect. Q2 runners now
persist prompt hashes, usage source and truncated transcripts.

## Conclusion

Raw success is concentrated in multi-turn file-edit tasks and is consistent with
a prompt/history representation difference, not with model capability. Causal
attribution requires a direct raw baseline; that is the primary Q2 experiment.
