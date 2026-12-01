# Repository and experimental integrity

- Phase 8 frozen: `bc8728e` / source `a9b2bc7`; worktree `C:/Users/yashsaton-phase8`.
- Qual4 worktree `C:/Users/yashsaton-qual4`, branch `qualification/phase8-9-causal`, based on `bc8728e`.
- Frozen production `c30a255` and prior artifacts untouched.
- Qual4 has one deliberate diagnostic source fix: `gateway.go` uses `DecodeOpenAIChatRequestAllow`; this is identified as a Phase 8 defect and was used only to validate the design, not to redefine the frozen candidate.
- Spend controller reused; ledger `evidence/spending_ledger.jsonl`; actual ?0.0105.
- Secrets only in temp env; no secret in reports.
