# 02: External research and prior art

Sources were read at the revisions listed. No external code was copied, and
no dependency was added.

| Source | Revision | What it does | Relevance |
|---|---|---|---|
| LiteLLM `hosted_vllm` transformation | 1.111.1 wheel; HEAD `65935f18` (2026-12-01) | Recursively strips `additionalProperties:false` and every `strict` key, then converts custom tools | The Phase 9 "advantage". It changes generation and validation together. In what we read, it does not keep the original contract for validation, and it can delete a parameter named `strict`. |
| LiteLLM `utils.py` tools block | same | Intended to strip the key generically; dead code because of a type check on the wrong object | Don't cite it as the mechanism |
| vLLM `_get_guided_json_from_tool` | v0.10.2 | Grammar only for `required` or a named tool | Explains why `auto` is prompt-only |
| vLLM `get_json_schema_from_tools`, `ToolParser.get_structural_tag`, `--tool-strict-level` | HEAD `e232e99f` | Newer releases can constrain tool calls with structural tags when `VLLM_ENFORCE_STRICT_TOOL_CALLING` is set, pinning arguments per `strict: true` | The same edit **would** relax a grammar on such deployments. That's why the profile is pinned to 0.10.2 and abstains on `strict` |
| vLLM online renderer | HEAD | Tools go to the template through `model_dump()`, and `strict` is kept when set | `strict:true` also changes prompt text |
| Gemini `FunctionDeclaration` | Vertex/Agent Platform REST reference (current) | Adds `parametersJsonSchema` (exclusive with `parameters`). The `Schema` type lists `anyOf`, `additionalProperties`, `ref`/`defs` | Path A for the 316 unique rejected schemas, but needs live verification |
| Google AI developer forum | thread "Function call tool with additionalProperties in parameters_json_schema fail with MALFORMED_FUNCTION_CALL" | User report of a regression with `additionalProperties` inside `parametersJsonSchema` | Gemini acceptance isn't stable enough to assume; test it live |
| Community Gemini adapters (`adk-gemini`, agentick) | current | Strip `additionalProperties`, collapse unions, inline refs | The common practice is silent weakening, which is the thing Baton refuses to do |

Topics not researched in depth this phase: XGrammar, Outlines, Guidance,
llama.cpp GBNF, SGLang, and function-calling benchmarks. On the evidenced
runtime there is no grammar involved, so they don't affect the first profile.
They matter for any future profile on a constrained-decoding backend, and are
in the backlog. We make **no claim** that separating generation guidance from
execution validation is new. Constrained-decoding stacks routinely validate
outputs afterwards, and this review didn't establish whether any gateway
already keeps two schemas explicitly.
