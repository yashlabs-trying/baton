# Architectural complexity

Added: 140 production lines / 9 removed, three production files, no new package for the fixes, no new dependency, no new transport, no new inference runtime. The validator remains one native implementation; the backend binding is one condition; the retry hint is one header; the regeneration fix is one assignment.

Removed complexity: no second validator, no schema scripting, no global escape repair, no request cache, no profile learning. The remaining complexity is the reference subset and the operator runtime assertion. Future work should reduce unsupported-reference ambiguity before adding features.
