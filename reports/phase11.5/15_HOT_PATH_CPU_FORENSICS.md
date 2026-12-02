# Hot-path CPU forensics

Measured local microbenchmarks:

- `ShapeOf`: ~47.6 ?s / 150 KB, 0 allocs (deterministic FNV after the cross-process fix; slower than Claude's process-local maphash report).
- affinity table update: ~102 ns, 0 allocs.
- pool selection: ~66 ns at 2 replicas, ~154 ns at 8, 0 allocs.
- long agent request: ~693 ?s context off, ~742 ?s observe, ~739 ?s pool3.
- MASI disabled ~50 ?s; applied ~82 ?s on the small fixture.

No CPU profile was captured in this integration; the reported 67% JSON-processing claim is historical and not independently re-profiled.
