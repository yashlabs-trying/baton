# 02 — Architecture and simplicity

**Preserved from Apex:** one module dependency (`yaml.v3`), no database, a stateless
selector, one transport, one validator, one physical-attempt model. Nothing in Apex II
adds a dependency, goroutine, background job, cache or protocol path.

**Ownership after Apex II:**
- *Original contract:* `OriginalTools` and the client's `response_format` schema are
  the only validation sources. Pruning, Gemini name translation and MASI change only
  what the model sees.
- *Enforceability:* the one source of truth is `schema.Schema.Unenforced`. Enforce
  eligibility, response validation, repair acceptance and MASI eligibility (which
  already abstains on any warning) all read it.
- *Runtime capability:* `generation.runtime` describes `backend.name` only. Routed
  providers use their registry capabilities.

**Session durability (decided, not just documented):** repeat counters are advisory
loop protection. They're bounded, live in memory and reset on restart. Billing,
authorization and enforcement don't depend on them. The JSONL journal is a write-only
audit trail. It holds one process per file, enforces a size cap (stops once, logs once,
one metric), re-reads its size every record so copy-truncate rotation works, sets 0600
on new and existing files, may leave a torn last line after a crash or full disk, and is
never replayed. A database was not reintroduced.

**Configuration lifecycle:** Baton has no hot reload. Configuration is read once at
start, so a policy can never be partially applied. Changes take effect on restart,
which follows the graceful-shutdown path.

**Complexity:** production LOC 27,156 → 27,344 (+188: enforceability classification,
journal bounds, stricter checks); packages 19 → 19; config fields 183 → 184
(`sessions.journal_max_bytes`). Historical archive removal was counted in Apex, not
here. Binary and container size are measured by the script (UNKNOWN here).

**Not changed, deliberately:** MASI and `tool_catalog` stay mutually exclusive. The
YAML parser is kept. No hot reload was added, since none was required.
