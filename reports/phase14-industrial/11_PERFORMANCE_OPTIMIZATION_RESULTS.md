# Performance optimization results

No new production hot-path optimization was made. The tool selector is skipped entirely when disabled or below `min_tools`. A one-shot gateway benchmark showed `BenchmarkGatewayTools` ~4.7 ms/op, 119,496 B/op, 580 allocs/op, but the sample is not a stable before/after comparison. Phase 13 performance gains are preserved by avoiding changes to the existing scanner/transport path.
