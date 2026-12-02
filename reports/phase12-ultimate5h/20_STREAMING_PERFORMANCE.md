# Streaming performance

Local mock SSE, 20 requests, 1 KiB input: TTFT p50 direct **1.04 ms**, Baton **1.38 ms**, LiteLLM **17.83 ms**. No native GPU streaming latency or slow-client test.
