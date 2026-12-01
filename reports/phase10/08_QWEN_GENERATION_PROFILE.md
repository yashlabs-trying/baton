# 08: Qwen generation profile

`qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false`, version 1, **experimental**.

- **Scope:** Baton model profile `qwen2.5-7b-instruct-awq` (template
  `cd8e9439…`), vLLM 0.10.2, Hermes parser, OpenAI Chat, `tool_choice`
  auto or absent, no `strict`, no `response_format`.
- **Transform:** remove `additionalProperties:false` from the **root** of each
  tool's `parameters` when the root has `type:"object"`. Nested,
  `true`-valued, and schema-valued occurrences are kept. Descriptions, names,
  required lists, enums, bounds, unions and refs are untouched.
- **Why only the root:** every Phase 9 schema was flat, so no evidence covers
  nested locations. LiteLLM's recursive removal is broader than the evidence.
- **Effect on the Phase 9 first-turn request:** removes 87 bytes (3 × 29),
  and the result is semantically identical to LiteLLM's upstream request
  (`TestPhase9FixtureMatchesLiteLLMDifference`).
- **On the Composio corpus:** the root has `additionalProperties:false` in 368
  of 2,782 unique schemas. The profile would transform 367 and refuse 1. This
  is coverage, not benefit. Benefit is unknown outside multiline coding tasks.
- **Rollback:** `mode: off`.
