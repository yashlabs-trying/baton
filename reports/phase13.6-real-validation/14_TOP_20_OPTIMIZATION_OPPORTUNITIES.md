# Top 20 optimization opportunities

The machine-readable ranked list is `evidence/optimization_register.json`.

1. **P0** Retry/refresh stale upstream connections so Baton does not return 502 EOF (confirmed 6 fresh + 1 historical).
2. **P1** Run a sealed 48-task calibrated holdout; the fresh 27-task development block does not generalize MASI.
3. **P1** Fix Baton tool continuation after a successful lookup (t01-t03 stopped before final artifact).
4. **P1** Rerun the full 188k propertyNames/validator oracle with the source corpus.
5. **P1** Measure FIFO admission head-of-line with small/medium/large live requests.
6. **P1** Pin and verify LiteLLM 1.112.0 (available version was 1.111.1).
7. **P1** Add GPT, Qwen and DeepSeek hosted agent families; Qwen 3.5 9B timed out here.
8. **P1** Add a direct-transformed MASI control, not only Baton-off.
9. **P2** Authorize read-only Composio GitHub/Sheets accounts and run the frozen enterprise tasks.
10. **P2** Test backend telemetry/restart/expected-completion with two replicas.
11. **P2** Use multi-worker LiteLLM and controlled keepalive before comparing gateway throughput.
12. **P2** Run 500/1,000 mixed concurrency and soak.
13. **P2** Run live regeneration-suppression recovery matrix.
14. **P2** Run race tests in Linux CI.
15. **P2** Pin the Qwen weight revision.
16. **P2** Freeze a true sealed holdout separate from development.
17. **P3** Reduce Baton cold-cache latency (5.38 s vs 2.34 s Direct in one cell).
18. **P3** Resolve LiteLLM 1 KiB sequential anomaly with identical HTTP connection policy.
19. **P3** Add an MCP shared-executor smoke.
20. **P3** Measure process RSS/allocation under live memory admission.
