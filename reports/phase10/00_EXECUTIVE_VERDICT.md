# 00: Executive verdict

**Implementation: PASS WITH CONDITIONS. Intelligence: LOCALLY IMPLEMENTED: LIVE VERIFICATION PENDING.**

- **Phase 9 holds up against its raw captures.** On all 16 first turns, the
  only model-visible difference between direct/Baton and LiteLLM was three
  root `additionalProperties:false` members. vLLM 0.10.2 applies no schema
  grammar for `tool_choice:"auto"`, so the keyword acted as *prompt text*.
  The direct intervention arm was never run, so this is not yet causally
  closed.
- **LiteLLM 1.111.1 does more than Phase 9 said.** It strips the key
  recursively and also deletes every `strict` key recursively, which can
  delete a tool parameter named `strict`. Its general stripping block is dead
  code.
- **MASI is built, minimal and off by default.** One compiled-in profile,
  matched exactly. It removes the root key from the model-facing bytes only,
  splicing the original body so everything else is byte-identical. It
  abstains on 8 conditions, and every delivered call is still validated
  against the original contract, streaming and parallel included. +566
  production lines, no new dependencies, no extra inference.
- **The disabled path is unchanged** (identical allocations, latency within
  noise). The applied path adds about 40–45 µs per request in the sandbox.
- **The corpus:** 2,782 unique Composio schemas. 368 have a root
  `additionalProperties:false`; MASI would transform 367 and refuse 1.
- **Gemini:** the 382 rejections are 316 unique schemas, and the per-keyword
  split earlier reports cited is nondeterministic. Upper-bound recoverable:
  219 of 316 via opt-in Paths B and C. Nothing implemented.
- **Pre-existing defect:** native regeneration resends the original bytes,
  so its `tool_choice:"required"` escalation never reaches vLLM. Each
  regenerated attempt is a wasted inference.
- **Next:** the 2-GPU-hour bundle in `tools/gpu_p10/` (seven arms, five
  partitions, frozen hypotheses). No GPU or credits were used in Phase 10.

Local verification ran in a sandbox without access to the Go module proxy.
It used a go.sum-verified yaml.v3 and omitted the SQLite driver. **Re-run it
on the development machine.**
