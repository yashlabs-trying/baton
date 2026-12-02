# Compiled-schema reuse

The spec allows a compiled-schema cache only if profiling justifies it. Profiling did: compiling the tool catalog on
every request costs

| catalog | compile us | cache hit us | compile KB/op | hit KB/op |
|---|---:|---:|---:|---:|
| 24 agent tools | 194 | 11.3 | 276 | 7.2 |
| 64 Composio tools | 758 | 48.1 | 817 | 31.0 |

That is more than Baton's whole small-request handler cost. Agents (opencode, codex and similar clients) resend the
same catalog every turn.

Design (internal/reliability/schemacache.go):
- Key: (tenant, SHA-256 of the exact schema bytes). A cross-tenant cache would reveal, through hit latency, whether
  another tenant uses a schema.
- LRU bounded by entries (default 512) and schema bytes held (default 2 MiB); a schema larger than the byte bound is
  compiled but never stored; compile errors are never cached; 0 disables it.
- Compiled schemas are immutable after `Compile` (verified: no writes outside the compiler; regexps compiled up front).
- Gauges: `baton_schema_cache_{hits,misses,evictions,entries,bytes}`.

Tests: tenant partition, LRU and byte bounds, error non-caching, concurrent use under `-race`, cached-vs-uncached
validation equality on 200 real schemas under eviction pressure, and a gateway-level hit test.
