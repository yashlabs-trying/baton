# Agent task correctness

Does putting Baton between an agent and vLLM change whether the agent's tasks
succeed? Final qualification Phase B, live on vLLM 0.34.0 with
Qwen2.5-7B-Instruct-AWQ. Source: `reports/final-qualification/AGENT_CORRECTNESS.md`;
raw rows with transcripts: `reports/final-qualification/raw/phaseB_rows_verified.jsonl.gz`.

## Design

30 file-producing coding and data tasks (20 original, 10 fresh controls frozen
before the run), 2 repetitions per arm, cyclic Latin-square order, temperature
0. A task succeeds only if the files it produced pass the verifier, run in a
bubblewrap sandbox. Arms were frozen before the run:

| Arm | Definition |
|---|---|
| A | Direct vLLM |
| B | LiteLLM 1.112.1 → vLLM |
| C | Baton, transparent (default features) |
| D | Baton + `tool_argument_repair {tools: [write_file], fields: [content]}` |
| E | Direct + the same repair applied in the client |
| F | Direct + `parallel_tool_calls: false` |
| S2 | Baton transparent + `parallel_tool_calls: false` |

## Results

<p align="center"><img src="../../assets/benchmarks/agent_task_success.svg" alt="Verified agent task success out of 60: A Direct 20, B LiteLLM 20, C Baton transparent 20, D Baton with escape repair 32, E Direct with client repair 32, F Direct sequential 22, S2 Baton sequential 22" width="720"></p>

| Arm | Verified success | Wilson 95% | Paired vs A (wins/losses/ties) | Tokens per success |
|---|---|---|---|---|
| A Direct | 20/60 (33.3%) | 22.7–45.9% | — | 4,156 |
| B LiteLLM | 20/60 (33.3%) | 22.7–45.9% | 0/0/60 | 4,190 |
| C Baton transparent | 20/60 (33.3%) | 22.7–45.9% | 0/0/60 | 3,764 |
| D Baton + repair | 32/60 (53.3%) | 40.9–65.4% | 12/0/48 | 2,389 |
| E Direct + client repair | 32/60 (53.3%) | 40.9–65.4% | 12/0/48 | 2,592 |
| F Direct + sequential | 22/60 (36.7%) | 25.6–49.3% | 2/0/58 | 3,331 |
| S2 Baton + sequential | 22/60 (36.7%) | 25.6–49.3% | 2/0/58 | 3,328 |

## What it shows

- **Baton is transparent by default.** Arm C matched Direct on every task in
  both repetitions.
- **The escape repair fixes one specific failure.** All 12 D wins are tasks
  where the model wrote a whole file into `write_file.content` with literal
  `\n` escapes, which produced a `SyntaxError`. Applying the same rule in the
  client (E) gave the identical result, so the benefit is the rule, not the
  gateway. Both repetitions gave identical outcomes, so the wins are 6
  distinct tasks × 2; the exact two-sided sign test on those 6 discordant
  tasks gives p = 0.031.
- **The remaining failures are model errors** (wrong arithmetic, missing
  required keys, no tool call, Python-dict syntax in a JSON file). No gateway
  can fix them, and Baton does not try.

## Gateway-originated errors and the 0.3.0 change

On the qualification build, arm C returned 3 and arm D 6 gateway-originated
errors: strict mode answered invalid model tool calls (undeclared tools,
schema violations) with HTTP 502, where Direct delivered the model's output.
None changed a task outcome in this run, but it ended those agent turns
differently from Direct. In `0.3.0-rc.1` the default became
`invalid_output: deliver`: the call is returned unchanged with
`X-Baton-Invalid-Output: delivered`. A replay of all 18 recorded events
through the release binary delivered 36/36 (stream and non-stream)
byte-identical to what the upstream sent, with no 502. The agent-task run
itself was not repeated live on the release build.

## Limits

- One model and runtime; the repair is model-specific and off by default.
- 30 tasks; small-sample intervals are wide (see the Wilson column).
- vLLM batching makes outputs not bit-reproducible; outcomes were stable
  across repetitions.
