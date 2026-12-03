# Intelligence Pareto frontier

On the independent 24-task confirmation cohort:

- **Lexical prune + restore:** 24/24, 10,501 tokens/success, 3.0 calls/success. **Dominated only by oracle.**
- **Oracle:** 24/24, 1,696 tokens/success, 3.0 calls/success. Diagnostic only.
- **Direct:** 15/24, 31,895 tokens/success, 3.6 calls/success.
- **Field-weighted:** 23/24, 16,432 tokens/success; worse than lexical on both dimensions.
- **Token-budget:** 24/24, 19,929 tokens/success; same quality, worse tokens.

The candidate is on the useful frontier; the oracle gap is a retrieval/context opportunity. No JSON or completion mechanism is on the frontier.
