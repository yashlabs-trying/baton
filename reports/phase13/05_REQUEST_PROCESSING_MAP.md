# Request processing map (in-process stage profile)

Each stage is timed in isolation on the same deterministic agent payload (`internal/agentpayload`). Baseline stages
measure the former code path; `12_decode_request` is the Phase 13 combined scan+decode; `0b_read_body_p13` is the
Phase 13 body reader. Microseconds and kilobytes per op, median.

| size | stage | baseline us | final us | baseline KB/op | final KB/op |
|---|---:|---:|---:|---:|---:|
| 1KiB | 0_read_body | 1.1 | 1.2 | 3 | 3 |
| 1KiB | 0b_read_body_p13 | - | 0.9 | - | 2 |
| 1KiB | 1_strict_scan | 12.1 | 11.8 | 10 | 10 |
| 1KiB | 2_typed_decode | 11.7 | 12.3 | 5 | 6 |
| 1KiB | 12_decode_request | - | 27.2 | - | 17 |
| 1KiB | 3_to_ir | 3.0 | 1.5 | 3 | 2 |
| 1KiB | 4_prompt_hash | 2.7 | 2.7 | 1 | 1 |
| 1KiB | 5_input_bytes | 0.0 | 0.0 | 0 | 0 |
| 100KiB | 0_read_body | 129.2 | 141.5 | 515 | 515 |
| 100KiB | 0b_read_body_p13 | - | 66.5 | - | 172 |
| 100KiB | 1_strict_scan | 372.1 | 283.5 | 160 | 160 |
| 100KiB | 2_typed_decode | 539.8 | 588.8 | 394 | 394 |
| 100KiB | 12_decode_request | - | 511.1 | - | 289 |
| 100KiB | 3_to_ir | 482.1 | 130.0 | 193 | 117 |
| 100KiB | 4_prompt_hash | 178.5 | 187.5 | 92 | 93 |
| 100KiB | 5_input_bytes | 0.2 | 0.2 | 0 | 0 |
| 1MiB | 0_read_body | 3,019.1 | 2,888.3 | 5,241 | 5,241 |
| 1MiB | 0b_read_body_p13 | - | 486.2 | - | 1,385 |
| 1MiB | 1_strict_scan | 2,701.4 | 1,725.7 | 542 | 542 |
| 1MiB | 2_typed_decode | 5,479.9 | 5,211.7 | 5,485 | 5,485 |
| 1MiB | 12_decode_request | - | 2,676.2 | - | 994 |
| 1MiB | 3_to_ir | 5,643.4 | 1,602.2 | 2,161 | 1,249 |
| 1MiB | 4_prompt_hash | 2,530.3 | 2,421.4 | 1,133 | 1,138 |
| 1MiB | 5_input_bytes | 2.3 | 2.3 | 0 | 0 |
| 8MiB | 0_read_body | 15,228.3 | 17,063.6 | 41,704 | 41,704 |
| 8MiB | 0b_read_body_p13 | - | 2,731.8 | - | 9,765 |
| 8MiB | 1_strict_scan | 20,452.4 | 12,180.8 | 3,488 | 3,488 |
| 8MiB | 2_typed_decode | 41,992.7 | 45,310.4 | 44,148 | 44,148 |
| 8MiB | 12_decode_request | - | 17,787.7 | - | 7,245 |
| 8MiB | 3_to_ir | 41,611.0 | 10,673.4 | 17,757 | 10,368 |
| 8MiB | 4_prompt_hash | 18,056.2 | 20,345.1 | 8,615 | 8,998 |
| 8MiB | 5_input_bytes | 19.0 | 20.1 | 0 | 0 |

Reading the table: at the baseline the strict scan, typed decode and to-IR stages each scale with body size, and the
handler pays all of them. In the final build, decode is one stage (`12_decode_request`), to-IR is cheaper because
content is unquoted once, and the read (`0b_read_body_p13`) allocates about 4n/3 instead of about 5n (`0_read_body`
keeps measuring `io.ReadAll` as the reference).

Caveats:
- Stage 4 benchmarks the former `json.Marshal` + HMAC in both columns. The candidate streams the same bytes into the
  MAC (byte-identical, no n-byte copy), and only when sessions are stored.
- The baseline file predates the combined decode stage. Separately timed stages are not additive (cache warmth), so
  compare `12_decode_request` with the interleaved A/B instead: at 1 KiB the baseline decoder took 26.6 us and the Phase 13 decoder 27.0 us (+1.5%),
  the only small-size cost of the skeleton bookkeeping (a size-threshold bypass is deferred as OPP-19).
