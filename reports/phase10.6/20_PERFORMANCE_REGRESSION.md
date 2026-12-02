# Performance regression

Local benchmark, noisy shared machine. Phase 10.6 medians (from the latest run): transformation ~39.4 µs / 392 allocs / 23.3 KB; disabled gateway ~114.8 µs / 446 allocs; applied gateway ~138.7 µs / 853 allocs. The frozen candidate's adjacent measurements were similar in range; the machine showed substantial run-to-run variance.

Corpus quiet re-run: compile p50 7.0 µs, p99 216 µs; Apply p50 8.5 µs, p99 210 µs. No new dependency, network call or extra inference. The disabled path has the same allocation profile as Phase 10 (no MASI object). No material regression is claimed or observed; a controlled paired benchmark is still desirable.
