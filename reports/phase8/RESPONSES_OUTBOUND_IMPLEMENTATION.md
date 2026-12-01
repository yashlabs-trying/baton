# Responses outbound implementation

Added `ProtoOpenAIResponses` and `internal/compat/proto_responses.go`:
- stateless ChatRequest -> Responses `input` items, `tools`, `tool_choice`, `max_output_tokens`, `text.format`, streaming.
- response decode: `output_text`, `function_call`, usage, incomplete -> length.
- SSE decoder: output text delta, function-call item/delta, completed/incomplete, error.

Provider definition `openai_responses` (`/responses`, Bearer, experimental/registered). Capability limits: no server-managed `previous_response_id`, no stored responses, no cancel, no provider-specific reasoning mapping. Live verification pending. ProviderBench now covers it with local fixtures: 7/7 cases.
