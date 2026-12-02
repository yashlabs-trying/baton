# Fuzz and metamorphic testing

- `FuzzPhase106Compile`: 21.04 s, 966,265 executions, 0 failures.
- `FuzzApply`: 21.13 s, 1,284,875 executions, 0 failures.

The transformation invariants remain: input immutable, abstention byte-identical, applied output strictly JSON, exact byte accounting, idempotence, literal escapes unchanged, and MASI decisions stable. The new compile fuzz checks that no accepted schema/instance pair panics. Large execution counts do not prove semantic correctness; the independent oracle suite carries that burden.
