# Responses outbound live validation

Baton route `p9/responses` (provider `openai_responses`) to AICredits:
- text: 200, content `OK.`, usage input 7/output 2.
- tool: 200, one tool call, finish `tool_calls`, usage 41/15.
- streaming: 200, content `OK.`, 3 events, usage 5/2.

Unit test verifies outbound URL `/responses`, `input`, `tools`, `max_output_tokens`, `text.format`, SSE event decoding. Limitations: stateless only; no server-managed continuation, stored responses, cancel, or provider-specific reasoning mapping. Live direct Responses tool call was not emitted by the same model in this run; do not use that as a Baton advantage.
