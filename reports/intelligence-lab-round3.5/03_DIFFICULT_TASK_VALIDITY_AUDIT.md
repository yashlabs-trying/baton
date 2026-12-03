# Difficult-task validity audit

- Automated audit of all 60 Round 3 tasks: 60/60 have required tools present, unique tool names, verifier, and at least four turns. No task-level structural defect found.
- Oracle still succeeded on only 11/60, indicating a model/orchestration floor rather than missing tool definitions. Deterministic reference workflows were not completed for every task; this remains a partial audit.
- The cross-model full catalogs exposed a separate benchmark defect: some Composio decoy names begin with digits, which Gemini rejects. The same 12 tasks were rerun after removing invalid names; Gemini then achieved 12/12. This is a provider-compatibility issue, not intelligence.
- No task was silently removed or tuned. The original difficult cohort remains frozen.
