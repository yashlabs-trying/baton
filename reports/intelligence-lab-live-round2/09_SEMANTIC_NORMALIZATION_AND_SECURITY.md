# Semantic normalization and security

- `python_literal_json` only rewrites `write_file` content for `.json` paths when the content is not JSON but is a **lossless** Python literal (dict/list/scalars), and never executes input.
- Stage C: 9/72 vs 6/72 baseline; 3 wins, 0 losses; all three wins are R_dp01 repeated. No additional calls. The normalized Python dict became valid JSON and passed the independent verifier.
- Four rewrites occurred in Round 1; three remained semantically wrong. The mechanism can fix representation, not reasoning.
- Adversarial structured outputs: ordinary generation produced markdown-fenced JSON (0/8 raw valid); after a **counterfactual** fence-stripping replay, 8/8 parsed and 6/8 were semantically correct. This is evidence for a separate agent-assisted envelope normalizer, not permission for a gateway to rewrite arbitrary content.
- Boundaries: no eval, no expressions/constructors/imports, no duplicate keys, no NaN/Inf, no non-string keys, no lossy containers, bounded size/depth, abstain when ambiguous. The original contract remains authoritative.
- **Verdict: narrow Level 3 normalization candidate; not a transparent gateway feature.**
