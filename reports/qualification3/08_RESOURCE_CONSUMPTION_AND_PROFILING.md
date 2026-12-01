# Resource consumption and profiling

## Measured resources

| Arm | CPU ms/req 1 KiB | CPU ms/req c=64 | Peak RSS | Binary |
|---|---:|---:|---:|---:|
| Minimal Go | 0.50 | 0.45 | 29?49 MB | ~10.5 MB |
| Phase 6.6 | 0.625 | 0.45 | 37?59 MB | 18.5 MB Linux |
| Unified default | 0.75 | 0.53 | 38?61 MB | 19.2 MB Linux |
| Unified route | 0.725 | 0.48 | 34?53 MB | 19.2 MB Linux |
| LiteLLM 1.111.1 | 20.2 | 14.7 | ~600 MB | Python process |

## Allocation profile (Go benchmarks)

- Provider lookup: 0 allocs.
- 4 MiB compat prepare: 14 allocs, 768 B/op.
- 4 MiB full decode/re-encode: ~3,700 allocs, 20?26 MB/op.
- Gateway no-tools: 226?227 allocs; tools: 406 allocs.
- Storage `RecordTurn`: 61 allocs, ~2.4 KB, ~0.2 ms.

## Bottleneck attribution

1. **Ingress JSON decode** dominates large request cost. This is required for
   strict validation and AgentIR; it is not removed.
2. **Full body re-encode** is avoidable and avoided on the fast path. If a
   provider requires a real transform, a splice is used; if a new body is
   required, decode/re-encode remains.
3. **Tool schema compilation** occurs per request: ~0.2 ms for 32 tools. Probable
   safe cache candidate because tool schemas repeat within a session.
4. **Prompt hash** re-marshals messages per turn; small but avoidable.
5. **SQLite turn write** ~0.2 ms; session-heavy workloads can dominate.
6. **Compat type decode** duplicates structs but not passes; one chunk decode
   per selected path.

## Profiles

No fresh CPU/heap profile was captured in Q3. The evidence is `-benchmem`,
process CPU ticks and VmHWM. A real pprof capture is a P1 item; do not treat this
as a profile-complete analysis.

## Resource waste

- Failed tasks consume tokens and calls; Q2 failed tasks are a large share of
  total work (see 16/17).
- LiteLLM proxy holds ~600 MB, a gateway-specific cost not required by Baton.
- Copying 4 MiB bodies is only material when the fast path is ineligible;
  otherwise the cost is one scan.
