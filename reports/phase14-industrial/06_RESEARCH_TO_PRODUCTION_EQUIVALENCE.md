# Research-to-production equivalence

- Unit fixture verifies deterministic selection, core retention, bounded output and no mutation.
- Full cross-language equivalence against the Python research selector was **not executed**; BM25 implementation details and token accounting differ.
- The Go selector is an engineering approximation of the frozen k=8 reference, not yet a proven bit-for-bit equivalent.
- This is a Gate E limitation; do not claim the research policy is production-equivalent without the Phase 14.5 fixture run.
