# 12 Generation transformation experiments

No live model was available in Phase 13.7. Every result here is offline, from recorded runs, or comes from deterministic gateway tests.

**Comparison sets available from recorded data:**
- Direct original.
- Direct transformed: Phase 12 arm E and Phase 10.7 arm E. This is the direct-transformed control that 13.6 lacked, and it was already run in Phase 12.
- Baton always-on: Phase 12 arm F and 13.6 Baton-MASI.
- Baton transparent: Phase 12 arm A and 13.6 Baton-off.

**Key observations:**
- Phase 12 arms E and F are **identical** (15/16, same 12,320 tokens). The MASI benefit is entirely the model-facing transformation: applying it directly produces the same result, and Baton adds nothing beyond applying it automatically.
- Phase 12 arms A and D are identical (2/16, 13,275 tokens).
- **Failure-conditioned recovery vs always-on:** see report 11. Recovery is ≥ always-on in every partition, and never better than Direct where nothing is flagged.

**Gateway tests (`internal/gateway/phase137_masirecover_test.go`):**
- With no signature, the original request is sent unchanged (one call).
- With the signature, there is exactly one regeneration using the profile representation, and the recovered call is committed.
- If recovery does not help, the original response is returned (two calls, never three).
- A one-liner with a legitimate string escape does not trigger recovery.
- Experimental mode is unchanged.

**Preregistered live test:** arms A–F on the sealed holdout (report 25).
