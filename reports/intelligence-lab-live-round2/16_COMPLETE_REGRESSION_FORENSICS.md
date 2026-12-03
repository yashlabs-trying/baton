# Complete regression forensics

- **R_lr03 / JSON reminder (all 3 repeats):** baseline read app.log and wrote answer.json; reminder read app.log then stopped after 2 turns. Earliest divergence: model termination after observation, not tool execution or verifier.
- **R_dp01 / JSON reminder:** baseline wrote Python dict and failed; reminder wrote `["regions": ...]` and failed. The reminder did not produce valid JSON and changed the failure shape.
- **N_lc00 / JSON + lexical:** baseline success became failure with combined policy; lexical alone had no loss. Catalog pruning plus an unrelated reminder is unsafe.
- **R_lc01 / lexical:** baseline made no usable call (prompt/context failure); lexical selected lookup and wrote the correct answer in all three repeats.
- **R_dp01 / normalization:** baseline Python literal failed; normalization rewrote to JSON and passed in all three repeats.
- No baseline loss was observed for lexical pruning on the 24 discovery or 24 confirmation tasks.
- Unknown/stochastic behavior remains; one seed/temperature does not prove determinism.
