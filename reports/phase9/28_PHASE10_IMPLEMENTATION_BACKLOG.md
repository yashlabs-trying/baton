# Phase 10 backlog

P0:
- B8-01 wire `DecodeOpenAIChatRequestAllow` in `internal/gateway/gateway.go` (currently `DecodeOpenAIChatRequest`); tests for allowed/denied/duplicate.
- B8-02 return 4xx (e.g., 422) for model-generated tool validation with structured details; re-test OpenAI SDK retries (target 1 physical attempt).
- B8-03 expose allowlist behavior across Anthropic/Responses ingress or reject config where unsupported.

P1:
- B8-04 Gemini strict policy product decision; optional approximation with original-schema enforcement.
- B8-05 Responses outbound breadth/live matrix; server-managed state explicitly unsupported.
- B8-06 usage cost propagation from AICredits.
- B8-07 schema cache/selection research; context/GPU confirmation.

P2: MCP stays external; recovery simplification if inert.
