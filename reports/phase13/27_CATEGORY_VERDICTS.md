# Category verdicts (15)

Category names are reconstructed from the specification's themes (section 89).

| category | verdict | basis |
|---|---:|---:|
| Large-request performance | PASS (local) | gateway-added reductions 1MiB 71.0%, 4MiB 71.5%, 8MiB 76.2%, 16MiB 72.3%, 32MiB 76.9%; 100 KiB 63.6% |
| Small-request overhead | PASS | interleaved A/B 1 KiB -4.2% / -4.4% |
| Memory boundedness | PASS | growth bounded by received bytes; optional body budget; bounded caches |
| Concurrency and throughput | PASS (local) | throughput higher in 19/19 cells; errors 20 -> 0 |
| Parser correctness | PASS | differential fuzz; one pre-existing bug fixed |
| Schema compatibility coverage | PARTIAL | default +13, opt-in +190 of 317 |
| Schema exactness / zero silent loss | PASS | oracle 277/277; negative control 11/12 (the miss is a no-op corruption) |
| Model-specific tool intelligence | PARTIAL | compiled-schema reuse implemented; no live model evidence |
| Cache intelligence | NOT ADVANCED (prepared) | existing observed accounting; KV events prepared |
| Backend awareness and recovery | PARTIAL | memory admission added; capability probe deferred |
| Waste and token optimization | PARTIAL | gateway-side waste removed; no token-side change |
| Security and tenant isolation | PASS | tenant-partitioned cache; no remote fetch; bounded allocation |
| Regression and reliability | PASS | full -race suite green; behaviour preserved |
| Competitive position vs LiteLLM (local) | PASS (local) | lower p50 in 29/29 cells; lower cumulative peak RSS in 27/29 (indicative only) |
| Live / production evidence | NOT TESTED | no paid or GPU work authorized |
