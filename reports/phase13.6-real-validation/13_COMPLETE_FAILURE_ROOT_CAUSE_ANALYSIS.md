# Complete failure root-cause analysis

## Fresh 27-task block
- **Baton gateway (CONFIRMED):** 502 `backend_unreachable`, upstream EOF. Affected c01 and r03 in Baton-MASI; c01, c09, d06 and t01 in Baton-off. Likely stale keepalive/closed upstream connection; no retry before generation. Earliest divergence: provider/backend selection, before model generation. This is not a model failure.
- **Model final-artifact failure (STRONG EVIDENCE):** many failures had a correct or partial tool call but no required output file. Direct/LiteLLM often behaved the same; Baton's tool continuation was worse on t01-t03.
- **Model non-JSON output (STRONG EVIDENCE):** Python dicts, plain prose, or malformed JSON in answer.json/log tasks. This is model behavior, not gateway validation.
- **Verifier/contract issue:** d06's original verifier expected an object while the task's initial data was a list; corrected before the final comparative run. r02 expected a string while the task allowed a number; corrected before the final run. Both were development-task defects, not Baton effects.
- **Schema/correctness:** propertyNames was unenforced before the P0 fix; four negative fixtures were false accepts. Fixed before comparative measurement; full oracle remains a gap.
- **External authorization:** Composio has no key/account; all enterprise results are BLOCKED, not failures of Baton.
- **Operational:** full Windows test execution was blocked by Application Control; race was blocked by cgo. These are verification-environment failures.
