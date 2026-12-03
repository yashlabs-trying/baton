# Frozen combined policy

**Research candidate only; no production integration.**

```json
{
 "activation": {
  "catalog_tools_max_observed": 80,
  "catalog_tools_min": 20,
  "explicit_client_authorization_required": true,
  "preserve_core_tools": true,
  "restore_on_missing_tool": true
 },
 "guarantees": [
  "original tool schemas remain authoritative",
  "original validation remains authoritative",
  "full catalog restored on a call to a pruned tool",
  "no hidden task labels or verifier data",
  "no additional model calls solely for selection"
 ],
 "limitations": [
  "only local lookup workflows tested",
  "behavior under ambiguous/multi-step catalogs unproven",
  "restore adds calls",
  "no external Composio execution",
  "no cross-model evidence"
 ],
 "mechanism": {
  "core": [
   "read_file",
   "write_file",
   "list_files",
   "run_python"
  ],
  "restore": true,
  "retrieval": "BM25 over tool name, description and parameters",
  "sticky_subset": true,
  "top_k": 8
 },
 "name": "round2_large_catalog_lexical_prune_v1",
 "not_included": [
  "json_reminder (failed replication)",
  "completion_contract (negative economics)",
  "typed_json_tool (no net gain)",
  "failure-conditioned MASI on fresh tasks (no gain)",
  "dependency expansion (not tested)"
 ],
 "status": "FROZEN CANDIDATE FOR LATER SEALED VALIDATION - NOT PRODUCTION"
}
```

Activation: an explicitly authorized request with at least 20 tools, where catalog selection is allowed. Apply sticky BM25 shortlist plus the four core tools; if the model requests a pruned tool, restore the complete authorized catalog for the next turn. Validate every call against the client's original tool schema. No JSON reminder, no completion contract, no typed tool, no MASI in this policy.

The policy is frozen for later sealed validation. It is not authorized for production and has not been evaluated on the sealed 42-task holdout.
