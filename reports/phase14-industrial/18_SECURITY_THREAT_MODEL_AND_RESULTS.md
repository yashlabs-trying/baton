# Security threat model and results

- Tool authorization/allowlist is checked before selection.
- Original tool identity is preserved for validation; selector cannot invent tools.
- No tool execution occurs in Baton.
- Credentials are not present in source or evidence.
- Unresolved: provider tool-name compatibility, live tenant isolation, cache identity, and full adversarial campaign.
