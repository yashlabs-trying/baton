# Gateway performance

Local matched evidence remains: unified ~0.8 ms and 34?61 MB vs LiteLLM proxy ~20 ms and ~600 MB at 1 KiB; 4 MiB compat prepare ~0.6 ms vs ~60 ms full re-encode.

Live end-to-end (10 Gemini calls per arm, small prompt): direct p50 1567 ms, LiteLLM 1502 ms, Baton 1485 ms. Provider/network latency dominates; differences are not attributable to the gateway. No live p99 claim is made.
