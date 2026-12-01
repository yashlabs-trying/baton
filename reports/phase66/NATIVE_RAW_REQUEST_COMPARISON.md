# Native vs raw request comparison

## Matched controls

- Same task manifest and verifier.
- Same messages, tools, sampling: temperature 0, seed 123, max_tokens 1024.
- Native: `/v1/chat/completions`, OpenAI `tools`, vLLM native tool parser.
- Raw: Baton renders the pinned Qwen template to `/v1/completions`; Hermes parser.
- Direct raw baseline: same renderer/template (object arguments), no Baton.

## Findings

| Property | Native | Baton raw |
|---|---|---|
| Template file | Qwen AWQ tokenizer template | pinned profile template |
| Template SHA-256 | `cd8e9439…` | `cd8e9439…` (identical) |
| Endpoint | chat/completions | completions |
| Tool schema serialization | OpenAI tools array → template | `<tools>` XML block from profile |
| Assistant tool-call history | `arguments` JSON string | `arguments` JSON object |
| Tool result rendering | template `<tool_response>` | identical template |
| Parser | vLLM native | Baton Hermes + schema validation |

The only observed byte-level difference in the reconstructed two-turn request is
the assistant tool-call arguments encoding:

```text
raw:    "arguments": {"path": "add_021.py"}
native: "arguments": "{\"path\":\"add_021.py\"}"
```

Raw prompt SHA-256 `851c213a…` (1,087 B); native-template prompt
`e79a856c…` (1,092 B). A local Jinja render using object arguments reproduces the
Baton raw prompt **byte-for-byte** (1,087 B), so the reconstruction is sound.

## What is not established

- Whether vLLM normalizes the native arguments string before template rendering.
- Whether the native parser or an auto-tool-choice constraint changes generation.
- Whether the 23-task gain would disappear with a direct raw baseline.

These are Q2 hypotheses, not conclusions. The parser is not assumed responsible.

Fixtures: `reports/phase66/fixtures/{baton_raw_prompt.txt,native_template_prompt.txt,prompt_diff.txt}`.
