# Final qualification verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED** for the tested Qwen/vLLM historical partition. **Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT.** **Efficiency: strong on the historical failed-trajectory partition; inconclusive fresh.** **Safety: PASS WITH CONDITIONS.** **Competitive: NOT TESTED.** **Profile: REMAIN DISABLED.**

Key answers:

1. Actual runtime identity: vLLM 0.10.2, Qwen2.5-7B-Instruct-AWQ, AWQ 4-bit, template hash matches, Hermes parser; weight revision not pinned.
2. GPU-host sandbox: FAILED (no user namespaces); local WSL bwrap used; generated code never ran on the GPU host.
3. Historical discrepancy reproduced: A 2/16, D 1/16, E 15/16, F 15/16.
4. Direct intervention improved generation: +13 successes, +81.25 pp, p=0.00049.
5. LiteLLM reversal: NOT TESTED (B/G unavailable).
6. MASI reproduced direct benefit: E=F=15/16; normalized inputs equal 16/16.
7. Effective inputs equivalent: yes after normalizing generated IDs.
8. Mechanism: model-visible schema generation effect; constrained-decoding separation unresolved.
9. Fresh improvements: +1/16; 10. regressions: 0/16.
11. Generalization beyond historical: NOT ESTABLISHED. 12. Escape preservation: INCONCLUSIVE (0/16 both). 13. General harm: floor-limited, INCONCLUSIVE.
14. Structural invalidity: no increase observed in historical; fresh undeclared tools rejected. 15. Original-contract prevention: local and live rejection observed; full replay not instrumented.
16. MASI-added calls: 0. 17. Tokens/success: see report 13. 18. Calls/success: see 13. 19. Time/success: see 13. 20. GPU resource differences: not attributable per task.
21. Failed-task expenditure share: A/D dominated; exact percentage not instrumented. 22-23. MASI prevents literal-newline file failures; other classes remain.
24. Baton vs LiteLLM: NOT TESTED. 25. LiteLLM better: unknown. 26. Baton advantage: original-contract enforcement and safe abstention around the same generation transformation.
27. Regeneration: NOT TESTED live. 28. Top efficiency opportunity: fix production profile activation and eliminate failed trajectories. 29. Broader qualification: yes, but only after binding fix and larger fresh/escape samples. 30. Remain disabled: yes.
31. GPU duration: ~40.7 min observed; cost not exposed. 32. Termination: services stopped; pod termination NOT confirmed ? user must terminate.

Do not initiate the championship.
