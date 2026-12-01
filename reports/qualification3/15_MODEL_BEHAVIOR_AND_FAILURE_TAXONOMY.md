# Model behavior and failure taxonomy

## Q2 failure counts (all arms, primary reason prefix)

| Class | Count |
|---|---:|
| import/execution failed | 317 |
| invalid JSON | 47 |
| wrong line count | 10 |
| missing/wrong output key | many small groups |
| missing output file | 12 |
| wrong numeric result | many small groups |

Per arm, the dominant failure is code execution/import failure, then invalid JSON.
The taxonomy is taken directly from verifier reason strings; it is not an LLM
judgement.

## Per-arm failure profile

| Arm | Dominant failure | Gateway errors |
|---|---|---:|
| Direct native | import/execution 63; invalid JSON 7 | 0 |
| LiteLLM native | import/execution 38; invalid JSON 6 | 0 |
| Baton native | import/execution 63; invalid JSON 7 | 1 |
| Direct raw | import/execution 69; invalid JSON 9 | 0 |
| Baton raw | import/execution 42; invalid JSON 9 | 4 |

## Gateway-controllable vs model-controllable

- Gateway/protocol: 4 Q2 raw errors (undeclared tool, incomplete envelope);
  tool schema/argument corruption; endpoint/auth failures.
- Model generation: import errors, wrong actions, bad code, double escaping.
- Environment/verifier: task-specific file/count mismatches.
- Benchmark: 6 direct-raw object-history control limitation.

## Safety boundary

A gateway can reject invalid tool calls and preserve representations. It cannot
safely invent missing code or repair arbitrary model reasoning. Any correction
must be allowlisted, revalidated, recorded and independently tested.
