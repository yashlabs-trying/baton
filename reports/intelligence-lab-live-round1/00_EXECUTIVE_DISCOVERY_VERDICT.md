# Live round 1: executive discovery verdict

**No new production-ready intelligence mechanism was established. One screening signal deserves replication: adding an explicit JSON-content reminder to the `write_file` description improved development success from 7/24 to 11/24 (+16.7 pp), with 5 intervention wins and 1 regression. The CI crosses zero (p=0.219), so this is a screening result, not a discovery claim.**

- Historical MASI remains a strong, narrow result. On this fresh 28-task screening partition, corrected Direct, LiteLLM, Baton transparent and Baton MASI-recover were all **8/28**; MASI gave no benefit on tasks without the historical failure signature.
- The first gateway comparison was invalid: the lab adapter sent an empty key and B/C/E returned 401 on all 28 tasks. That run is preserved as an operational failure and excluded. The corrected rerun is the source of the gateway parity result.
- Native vLLM `guided_json` on 8 JSON tasks produced **8/8 valid JSON and 6/8 semantic correctness**, exactly matching ordinary generation: **no measurable benefit** in this saturated screen.
- Safe Python-literal normalization recovered **1** additional verified task (8/24 vs 7/24), with **0** regressions, **4** rewrites, and no extra inference. Three rewrites remained semantically wrong. It is a promising low-risk screening result, not a broad improvement.
- Large-catalog pruning showed the largest token reduction on four tasks: lexical prune with restore **4/4 vs 2/4** and oracle subset **4/4 vs 2/4**. Oracle is diagnostic only; lexical pruning is a screening candidate. Compact schema annotations did not improve tokens/success in this small cohort.
- Completion-aware execution activated **9** times, produced **no** additional success, and consumed **+31,006 tokens / +11 calls**: negative economics in this round.
- Typed JSON tool added calls and tokens (8/24 vs 7/24, 7 wins/6 losses) with no defensible net gain.
- **Sealed holdout untouched.** No Stage C replication, no Stage D evaluation and no production architecture claim.
- GPU services stopped at **09:49:49 UTC** after about **58.8 minutes**; 2 MiB remained. **Pod termination is not confirmed.** No AICredits or paid Composio inference was used.
