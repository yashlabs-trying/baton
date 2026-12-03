# Tool intelligence implementation

- Config: `tool_catalog.mode: experimental`, `min_tools >= 20`, `k: 1..32`, nonempty `core`.
- Selector: `internal/toolselect`; deterministic BM25 over name/description/parameters, core retention, stable tie-break, bounded shortlist.
- Applied: `OriginalTools = ir.Tools`, `ir.Tools = selected`, `RawBody = nil`, response headers `X-Baton-Tool-Catalog`, selected/original counts.
- Validation: `buildToolSet` uses `OriginalTools` when present; a model-facing shortlist cannot weaken authoritative validation.
- Restoration: only the documented full-catalog contract; selective restoration is **not implemented**.
- Default: **off**. No live qualification.
