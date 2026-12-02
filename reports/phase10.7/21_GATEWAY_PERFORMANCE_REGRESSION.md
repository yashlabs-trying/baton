# Gateway performance regression

Local frozen-tag benchmark: transformation median ~25.6 µs / 392 allocs / 23.3 KB; disabled non-stream gateway ~54.4 µs / 446 allocs; MASI-applied non-stream ~91.6 µs / 853 allocs. The machine was shared and noisy; no material disabled-path regression was observed in this sample. Full p50/p95 throughput and RSS testing remains pending.
