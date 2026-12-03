# Round 2 executive discovery verdict

**The dominant Round 2 result is tool-catalog intelligence, not the JSON reminder. Lexical catalog pruning with restoration was independently confirmed on two new large-catalog development cohorts. The original JSON reminder failed exact Stage C replication.**

- **Lexical pruning k=8 + restore:** discovery **24/24 vs 10/24**; independent confirmation **24/24 vs 15/24**. Confirmation tokens/success **10,501 vs 31,895** (-67.1%), calls/success **3.0 vs 3.6**. Nine confirmation wins, zero losses.
- **Oracle sufficient subset:** 24/24, **1,696 tokens/success**, but it is diagnostic only.
- **JSON reminder:** Stage C exact replication **3/72 vs 6/72 baseline; 0 wins, 3 losses**. It did not replicate. In screening it was 11/24 vs 7/24, but that signal is not stable. Do not promote it.
- **Python-literal normalization:** Stage C **9/72 vs 6/72; 3 wins, 0 losses**, all three from R_dp01; zero extra calls. Narrow but safe development signal.
- **Native guided JSON:** targeted adversarial cohort: ordinary generation **0/8 valid JSON**, guided_json **7/8 valid and semantic** (one transient connection error). This is the strongest generation-side signal and needs replication.
- **Combined policy:** no additive benefit. Lexical 23/24; JSON+lexical 23/24 with one regression; JSON alone 9/24. JSON reminder interferes with catalog-only tasks.
- **Completion/typed-tool:** rejected from Round 1; not repeated.
- **Cross-model:** NOT TESTED; no hosted spend was authorized in this round.
- **Sealed holdout:** untouched.
- GPU services stopped at **11:12:21 UTC** after **63.35 minutes**; 1 MiB after stop. **Pod termination is not confirmed.**
