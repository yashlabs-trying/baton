# Generation applicability and overhead

- Conservative activation would require an explicit structured-output requirement, backend support for `guided_json`, a known JSON-schema dialect, and an enforceable original contract.
- The mechanism is not suitable for ordinary conversational requests or tool-call streams where the runtime does not constrain the actual tool-argument grammar.
- Grammar compilation/cache and first-token overhead were not measured; do not claim positive latency economics.
- If the original contract requires exact bytes or a different envelope, abstain. Use deterministic normalization only under its separate Level 3 authorization.
