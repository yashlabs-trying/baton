# Intelligence runtime overhead

- BM25 selector cost was not instrumented live; the offline recall analysis is CPU-only and does not establish production latency.
- No catalog indexing at 100/500/1,000 tools was benchmarked.
- The k8 policy's gateway overhead is not measured. Do not claim near-zero overhead without instrumentation.
