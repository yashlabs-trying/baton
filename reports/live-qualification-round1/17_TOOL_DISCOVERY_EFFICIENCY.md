# Tool discovery efficiency

- Static catalog discovery: 3,000 tools in 30 pages; no LLM calls.
- Schema size overhead: p50 449 B, p95 3.4 KB, max 127 KB. At 5/10/25/50 tools, schema bytes scale roughly linearly; no paid large-catalog test was run.
- Composio meta search returned GitHub tools; schema retrieval returned 200.
- Session discovery adds no model calls for catalog listing, but dynamic per-task discovery was not compared against static lists under a model. Mark discovery-strategy comparison **NOT TESTED**.
