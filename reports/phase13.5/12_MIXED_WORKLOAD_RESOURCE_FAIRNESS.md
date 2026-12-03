# Mixed-workload resource fairness

Fresh gateway per configuration; mock upstream answers after 200 ms (holds memory like a slow model). Four classes
run together for 15 s: chat 1 KiB x16, streaming 10 KiB x8, agent 1 MiB x16, large 8 MiB x48 (384 MiB of bodies in
flight). Single run per configuration. All measurements are local: one 2-vCPU, 8 GiB cloud workspace (go1.24.7) with client, gateway and mock upstream co-located on loopback. No GPU, no paid API, no live model inference.

| configuration | peak RSS MiB | RSS after 3 s | successes | refused | chat p99 ms | chat ok | agent ok | agent p50 ms | 8 MiB ok | 8 MiB wait p99 ms |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| p13_none | 1583 | 1166 | 1311 | 0 | 1311 | 367 | 340 | 703 | 424 | 0 |
| p13_body_budget_256MiB | 1065 | 1014 | 1393 | 949 | 909 | 449 | 375 | 616 | 350 | 0 |
| p135_admission_disabled | 1493 | 1321 | 1296 | 0 | 1075 | 365 | 327 | 705 | 424 | 0 |
| p135_memory_admission_1GiB | 1073 | 986 | 1373 | 0 | 815 | 508 | 204 | 1183 | 414 | 1234 |

Findings:
- Memory admission bounds peak RSS like the Phase 13 body budget while refusing nothing, keeps 8 MiB throughput
  close to unbounded operation, and gives small requests the best latency of all configurations.
- Cost: 1 MiB requests (charged, so queued) wait behind 8 MiB requests in the single FIFO (head-of-line blocking);
  their successes fell. A size-aware queue or a per-class reserve is the next refinement (not implemented: it needs
  a starvation-free design and its own qualification).
- The body budget refuses most large requests under this load.
