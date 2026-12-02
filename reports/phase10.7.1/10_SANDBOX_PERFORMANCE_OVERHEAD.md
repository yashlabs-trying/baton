# Sandbox performance overhead

Local WSL measurements: cold preflight 44.6 ms; sandbox Python median 41.4 ms over five runs; trusted host Python median 30.2 ms; median sandbox overhead ~11.2 ms per execution. This is a local generated-code verification cost, not model inference time. It is applied identically to all arms.

The capture proxy buffers responses and must not be used for native streaming latency. Gateway/inference timing remains separate.
