# 12: Error handling and recovery

- Invalid model calls reuse Phase 8's contract: code `schema_invalid`,
  violations by path and code (no values), the `X-Baton-Tool-*` outcome
  headers, and `semantic_unverified`.
- MASI adds `X-Baton-Schema-Profile`, `-Outcome`, `-Abstain` and
  `-Tools-Transformed` headers. They're set before any byte is written, so
  error responses carry them too. Operators can tell "model produced an
  extra field under a relaxed schema" from "gateway failure".
- Categories stay separate: client errors (400, `invalid_tool_schema`),
  unsupported configuration (startup error), abstention (normal forwarding
  plus diagnostics), model-generated invalid calls (502), and gateway faults
  (500).
- **No extra inference.** MASI never retries, repairs, regenerates or calls a
  model. Config validation requires `regeneration.enabled=false` and
  `tool_argument_repair.enabled=false` while MASI is on.
- **Pre-existing defect found:** on the native path, `regenRequest` copies
  `RawBody`, and the backend fast path forwards it. So a regenerated attempt
  sends the client's original bytes again, and the intended
  `tool_choice:"required"` never reaches vLLM (`evidence/native_regen_rawbody_probe.txt`:
  2 attempts, both byte-identical to the client request). At temperature 0
  this wastes a full inference. It likely explains Phase 9's "recovery
  inert". Not fixed here: it changes a separate feature's live behavior. It's
  in the backlog.
- Phase 9 also found that the OpenAI SDK retries 502s anyway. That is still
  true and is out of MASI's scope.
