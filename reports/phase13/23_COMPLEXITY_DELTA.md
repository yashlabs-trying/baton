# Complexity delta

| area | added | removed |
|---|---:|---:|
| other | 2 | 0 |
| prod | 1652 | 54 |
| prod:cmd/gateway | 5 | 1 |
| prod:internal/agentpayload | 59 | 0 |
| prod:internal/backend | 4 | 1 |
| prod:internal/compat | 828 | 2 |
| prod:internal/controlplane | 34 | 4 |
| prod:internal/gateway | 239 | 12 |
| prod:internal/parser | 153 | 0 |
| prod:internal/protocol | 214 | 33 |
| prod:internal/reliability | 116 | 1 |
| test | 1740 | 0 |
| tools | 518 | 0 |

Dependency changes: 0 lines in go.mod/go.sum. New services, transports or background goroutines: none.
New configuration keys:
- server.max_inflight_body_bytes (default 0 = off)
- reliability.schema_cache_entries (default 512)
- reliability.schema_cache_bytes (default 2 MiB)
- providers[].schema_relaxation (none | closed_objects; default none)
