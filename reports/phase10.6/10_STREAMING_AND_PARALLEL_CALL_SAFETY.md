# Streaming and parallel-call safety

The existing barrier is preserved: native tool starts/fragments are buffered; validation runs after the upstream stream completes; `commitStream` emits only a fully valid batch. Local tests pass for fragmented valid calls, invalid extra properties, one-valid/one-invalid parallel batches, and race-tested concurrent requests.

Test `TestPhase106MASIBackendMismatchAbstains` confirms an unmatched backend gets original bytes. No new buffering or lifecycle was added. Live SSE, client cancellation, slow clients and a downstream executor remain NOT TESTED.
