# Body read and memory admission

`readBody` (internal/gateway/body.go) replaces `io.ReadAll` inside the `MaxBytesReader`:
- With a declared Content-Length, the buffer grows 4x and snaps to exactly the declared length once that is within
  2x of the next step: about 4n/3 of allocation, exactly n up to 64 KiB. Without one, it doubles (at most 2n).
- Capacity is added only after bytes arrive and never exceeds 8x the bytes received, so a client that declares
  64 MiB and stalls cannot make the gateway commit 64 MiB (`TestReadBodyDoesNotTrustDeclaredLength`).
- It probes one byte before every growth, so a body ending exactly at a boundary never triggers growth.
- A declared length above `max_body_bytes` gets 413 without reading. A body longer than declared gets 413; a shorter
  one gets 400.
- `server.max_inflight_body_bytes` (opt-in) is a lock-free global budget of body bytes held by in-flight requests.
  Bodies of 64 KiB or less are not charged, so small requests are never starved. Exhaustion returns 503 `overloaded`
  with Retry-After and `baton_body_budget_rejected_total`. Charges are released when the request ends, on every path.

Verification: differential tests against `io.ReadAll` (iotest one-byte/half/data-error readers, declared and
chunked), boundary tests, `FuzzReadBody` (random chunking, lengths, limits, budget; checks no budget leak), concurrent
accounting under `-race`, and handler-level 413/503 tests. An attempt to avoid zeroing through append-make was
measured and reverted: it rounds capacity up to a size class, which breaks the exact-capacity invariant that the limit
check and budget rely on (the tests caught it).
