# Frozen final policy

```json
{
 "activation": {
  "client_authorization": true,
  "core": [
   "read_file",
   "write_file",
   "list_files",
   "run_python"
  ],
  "min_tools": 20,
  "restore_on_requested_pruned_tool": true,
  "shortlist_k": 8
 },
 "conditions": [
  "Round2 confirmation 24/24 vs 15/24",
  "Round3 constructed 60-task cohort failed to generalize (2/60 vs 1/60)",
  "guided generation strong but not integrated"
 ],
 "limitations": [
  "no diverse-workload success gain",
  "no cross-model",
  "no real accounts",
  "no cache/compute attribution",
  "sealed holdout unopened"
 ],
 "policy": "round2_large_catalog_lexical_prune_v1",
 "rejected_variants": [
  "k2 universal",
  "k4 universal",
  "k6 universal",
  "JSON reminder",
  "completion continuation",
  "typed JSON tool",
  "field weighted",
  "token budget"
 ],
 "status": "FROZEN REFERENCE; NO ROUND 3 REPLACEMENT PROMOTED"
}
```

**Final decision:** preserve the Round 2 k8 lexical policy as the research reference. Do not promote k2/k4/k6, JSON reminder, completion continuation, typed JSON tool, field-weighted or token-budget variants. Guided JSON is a separate Level 2 candidate requiring backend/applicability validation. No production integration.
