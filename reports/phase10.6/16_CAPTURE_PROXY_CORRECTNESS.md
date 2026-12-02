# Capture proxy correctness

The corrected `tools/phase10_5/safe_capture_proxy.py` was independently exercised (`capture_proxy_results.json`):

- capture-only: exact request bytes, exact full capture;
- drop: only root false removal on an eligible object, compact reserialization;
- restore: replaces the whole parameters object from the manifest, preserving the original key order (`additionalProperties`, `type`, `properties`);
- large request: 2,100,061 bytes captured in full (2,800,084 base64 bytes), no 2 MB truncation;
- concurrent write lock is present.

Residual limitations: the proxy still buffers responses, so it is not a streaming-latency instrument; capture output has no explicit per-attempt task ID beyond the label/path unless the harness adds it; restore is only exact when the implementation matches the frozen manifest schema. GPU use is NOT AUTHORIZED.
