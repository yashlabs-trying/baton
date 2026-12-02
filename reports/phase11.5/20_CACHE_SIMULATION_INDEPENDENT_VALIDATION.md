# Cache simulation independent validation

The supplied simulator was run independently (315 rows, five seeds). It reproduces the direction of Claude's reported result: cache_load/session affinity reduce re-prefill and p95 versus round-robin in shared-prefix workloads; cache_load is more robust under skew; unique-prompt workloads can favor simpler policies. The simulator's absolute latency depends on its prefill/queue/cache model, so these are **SIMULATED**, not GPU results. A two-replica live experiment is required.
