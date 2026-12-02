# Agent success and failure analysis

- 18/20 per arm; failures identical.
- Gemini: omitted the trailing newline in exact-copy tasks, or wrote a transformed file; verifier rejected.
- Haiku: 10/10, including exact bytes.
- No gateway-induced corruption observed.
- Baton's strict tool/schema validation did not change success on this suite; it rejected one invalid parallel call in the separate protocol matrix.
- Failed trajectories consumed the same tokens as successful ones because failures were output/verifier failures, not gateway retries.
