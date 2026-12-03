# Final frozen policy

**Preserve `round2_large_catalog_lexical_prune_v1`.**

- Explicit client authorization.
- At least 20 tools.
- Sticky BM25 k=8, core workspace tools, full restore on a pruned-tool request.
- Original schemas and validation remain authoritative.
- Rejected: universal k2/k4/k6, adaptive heuristic, JSON reminder, completion continuation, typed JSON tool, untested dependency/selective restoration.
- Guided JSON is a separate Level 2 candidate, not part of this policy.
- No production integration.
