# Conformance

## Supplied suite

`tests/providerconformance` is the supplied differential suite, ported into the
Baton module and run against the integrated `internal/compat` package.

```
go test ./tests/providerconformance/ -count=1
ok ... 3.071s
```

| Outcome | Cases |
|---|---:|
| match | 550 |
| documented deviation | 43 |
| LiteLLM sent invalid wire, Baton correct | 8 |
| skipped (not like-for-like) | 4 |
| **mismatch** | **0** |
| **total** | **605** |

Provider states from the same run: 77 `locally_verified`, 37 `registered`,
0 `live_verified`.

Documented deviations are unchanged from the research package and are listed in
`tests/providerconformance/README.md`; they cover null stripping, Ollama tool
history, DeepInfra tool_choice, HuggingFace body leakage, Azure auth, finish
reason for Cohere/Ollama tools, deterministic tool ids, compact arguments and
two LiteLLM wire bugs.

## Revision coverage

The supplied LiteLLM captures are from `v1.83.14-stable`
(`3d2b8fed3281f60fcf6908c43df7823d6966897d`). A second LiteLLM revision was not
available offline, so no cross-revision diff was run. The official-contract
assertions in the suite are revision-independent.

## Coverage beyond the 605 cases

`ProviderBench LOCAL` adds 798 independent contract cases across all 114
definitions (see `PROVIDERBENCH.md`): 796 pass, 2 explicitly `unsupported`.

## Correctness properties enforced by integration tests

- Same-protocol requests preserve the original client bytes except for the
  members compatibility requires (model rewrite, provider-mandated drops).
- Cross-protocol responses preserve tool name, arguments, ids, finish reason and
  usage; Anthropic/Gemini/Cohere/Ollama fixtures are decoded end to end.
- Structured output is mapped for OpenAI, Gemini (`response_schema`), Cohere
  (`response_format`) and Ollama (`format` schema). Anthropic and Bedrock
  reject it before any network call instead of silently dropping it.
- Upstream truncation/error finish reasons are not rewritten to `tool_calls` by
  the compat layer; Baton's existing reliability rules decide delivery.
- Error status and `Retry-After` are preserved in `backend.Error`.

