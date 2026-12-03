# Complexity and code removal

- Before: 24,255 production Go LOC, 16 packages. After: **24,568**, 17 packages, +313 LOC, +1 package, **0 new dependencies**.
- Added `internal/toolselect` and a config gate; no existing path was deleted.
- No safe deletion was justified by evidence in this phase. Rejected research mechanisms are not production paths.
- The added complexity is isolated and off by default; ordinary requests perform no BM25 or catalog work.
- This is not a net simplification claim. Essential complexity remains in protocol compatibility, schema validation and transport.
