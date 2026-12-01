# 11: Parallel tool-call integrity

- Each call keeps its index and id through the existing `callBuffer`.
- Each call is validated against the original schema for its own tool name.
- If any call is invalid, the batch outcome is invalid and **no call is
  delivered** (`TestMASIParallelBatchOneInvalidDeliversNothing`, streaming and
  non-streaming). This is Phase 8's batch rule, kept unchanged. OpenAI Chat
  can't express partial success, and no such semantics were invented.
- Cross-request isolation: 40 concurrent requests, all declaring tool `t`,
  each with a different `maximum`, all receiving `{"n":5}`. Every request was
  accepted or rejected according to its own contract
  (`TestMASIConcurrentRequestsIsolated`, also run under `-race` three times).
  There is no shared mutable state. The registry is read-only, and the
  compiled tool set lives on the request.
