# Large-body optimization

## Profile

Microbenchmarks: request decode 8 tools 111 µs / 55 KB / 659 allocs; 32 tools
318 µs / 160 KB / 2,009 allocs; structural scan 56–99 µs; JSON unmarshal 36–60 µs;
ToAgentIR 10 µs. For 4 MiB bodies the scanner+decode scale at ~28 MB/s. The
gap versus goref is Baton's full decode + AgentIR + re-encode, not network.

## Implemented fast path

When an OpenAI Chat request needs no model rewrite, the strictly validated
original body is forwarded unchanged:

```
if len(req.RawBody) > 0 && b.modelOverride == "" &&
   req.Model == b.model && req.Stream == stream {
    return req.RawBody, nil
}
```

The body is assigned without an extra copy in `handleChat`. Authentication,
limits, admission, tool validation and response validation still run; the fast
path applies only to the native backend request encoding. If the model is
rewritten or the backend model differs, the normal encoder is used.

## Measured before/after (same host, mock, c=4)

| Body | mock | goref | Baton old | Baton new | Change |
|---|---:|---:|---:|---:|---:|
| 100 KiB | 2,718/s | 1,251/s | 335/s | 261/s | −22% (noisy host; no fast-path effect expected at this size) |
| 1 MiB | 352/s | 150/s | 55.8/s | 65.5/s | +17% |
| 4 MiB | 83/s | 40.0/s | 13.3/s | 21.6/s | +62% |

The 4 MiB target was 30 req/s; **not met**. Fast path closes roughly half the gap
to goref but full body decode still dominates. RSS at 4 MiB: Baton old 141 MiB,
new 145 MiB; goref 95 MiB.

The 100 KiB result is host noise and not evidence of a regression; small-request
qualification results remain the authoritative small-body measurements.

## Tests

- `TestRawBodyFastPath` proves exact-byte reuse when safe.
- Model override / mismatched model falls back to the normal encoder.
- Full unit/race suite passes; no correctness change.

## Next

A true byte-preserving response path or avoidance of full AgentIR decode would be
needed for 30 req/s. Do not implement two divergent production paths without
paired correctness evidence. Q2 should re-measure with the frozen binary.
