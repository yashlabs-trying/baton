# Tool generalization cohort

60 constructed tasks, frozen before execution, six families:
- ambiguous selection (10)
- similar capabilities (10)
- multi-step search→retrieve (20)
- cross-application lookup (10)
- long-horizon repeated lookup (10)

Catalogs: 10 / 20 / 50 tools. Required-tool metadata is evaluation-only and never enters the selector. Initial files are empty; independent JSON verifier checks `answer.json`.

This cohort deliberately includes tasks the model may fail even with privileged tools. It is not a sealed holdout and has not been used to tune policy.
