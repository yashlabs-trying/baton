# Architectural complexity

## Size and dependencies

| Metric | Value |
|---|---:|
| Go modules | 28 (unchanged) |
| `cmd/gateway` package deps | 236 Linux |
| Compat non-test source | ~7.5k lines incl. 2,060-model table |
| New integration files | ~0.75k lines |
| Gateway binary growth | +3.6% |
| Protocol engines | 6 shared |
| Provider definitions | 114 / 105 unique |
| Aliases/deployments | 9 |

## Essential complexity

- Six wire protocols genuinely differ; shared engines are the minimum.
- Strict ingress, validation, transactions, recovery and accounting are Baton's
  product, not accidental layers.
- Provider catalog is data, compiled once; lookup is one map access.

## Removed / avoided

- Duplicate transport removed into `backend.Transport`.
- Duplicate body serialiser removed into `protocol.BuildOpenAIChatBody`.
- Duplicate tool-slot mapping removed into `toolSlotTracker`.
- No second recovery controller or provider abstraction was added.

## Remaining complexity risks

- Two OpenAI chunk type families (compat vs protocol) create type duplication.
- 37 uncaptured provider definitions can drift.
- Two disabled experimental options add branches and tests.
- Capability metadata table is large but data-only.
- Session/prompt hashing and per-request tool schema compilation are repeated
  work.

## Verdict

Complexity is dominated by genuine protocol/capability breadth, not speculative
abstraction. The most defensible simplification is to keep fast paths shared and
remove inert repair if GPU evidence does not justify it.
