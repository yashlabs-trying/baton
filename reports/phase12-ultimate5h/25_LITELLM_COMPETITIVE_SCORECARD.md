# LiteLLM competitive scorecard

Local gateway: Baton 1.34 ms p50 at 1 KiB vs LiteLLM 18.32 ms; Baton 687 rps at 500 concurrency vs 64.7; Baton RSS ~18 MB vs ~587 MB. Direct upstream is 0.89 ms/728 rps. Baton has a clear local gateway advantage in this configuration.

Agent/task comparison against LiteLLM was **NOT RUN**. No claim of better agent intelligence, token economics or GPU efficiency than LiteLLM is made.
