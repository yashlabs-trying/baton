# Adversarial correctness and security

- Tool catalog fixtures used local, bounded schemas; original validation remains authoritative.
- Required-tool metadata is evaluation-only and does not enter selection.
- No unauthorized tool was executed; external accounts were unavailable.
- k2's 78.3% required recall is a correctness risk; it must not be promoted without an abstention/recall guard.
- Guided JSON improves structural validity but does not guarantee semantic correctness; 4/24 cases remained wrong.
- Normalization was not newly executed in Round 3; Round 2 constraints remain (no eval, no expressions, lossless only, abstain when ambiguous).
- Transport duplicate-replay safety remains the lab fix `9846f62`, verified in prior rounds.
- Sealed holdout untouched.
