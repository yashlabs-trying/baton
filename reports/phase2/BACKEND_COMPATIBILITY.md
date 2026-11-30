# Phase 2 — Backend Compatibility

## 1. Backends

| Backend | Transport | Native parse | Raw | Live status |
|---|---|---|---|---|
| vLLM 0.34.0 | OpenAI HTTP | yes | yes | **Verified** (7B AWQ, 50 tasks) |
| SGLang | OpenAI HTTP | yes (model-specific parser) | yes | Adapter-compatible, **not live-run** |
| llama.cpp 0.3.38 | OpenAI HTTP | no | yes | CPU protocol/task verified |
| Other OpenAI-compatible | OpenAI HTTP | declared per config | declared | Not certified |

The SGLang adapter is the existing OpenAI-compatible transport configured with
`profiles/backends/sglang.yaml` and `configs/sglang.yaml`. No SGLang-specific code was
added; only base URL, capability flags, and parser selection differ. This is intentional:
duplicating transport for a compatible surface would be unjustified.

## 2. Capability contract

The small `backend.Capabilities` struct distinguishes:

- native tool parsing,
- structured output,
- raw completion,
- usage,
- cancellation.

Unknown/undeclared capability is false; no dynamic discovery converts it to true. A
request that needs a missing capability returns a typed error rather than silently
falling back.

## 3. Cancellation and health

Both vLLM and SGLang receive the request context and support cancellation at the HTTP
transport. `/readyz` probes backend health. A backend disconnect before commitment is
retryable only within the bounded execution policy; after commitment it is reported as
uncertain and not retried.

## 4. SGLang experiment plan (not executed)

Serve the same 7B AWQ checkpoint with the model-appropriate tool parser, then run the same
50-task harness against:
1. direct SGLang native,
2. Baton native,
3. direct SGLang with equivalent recovery if supported,
4. Baton raw if SGLang raw is reliable.

Record parser name, SGLang version/commit, template/tokenizer, structured-generation
configuration, and unavoidable differences. Do not reuse vLLM's parser assumptions.

**Status: BLOCKED — no usable GPU session; the new pod SSH endpoint timed out before setup.**

## 5. Known limitations

- No live SGLang evidence; no claim of equivalence with vLLM.
- No backend tokenization integration in the gateway.
- Raw path usage is unavailable on vLLM `/v1/completions` and is reported as unavailable.
