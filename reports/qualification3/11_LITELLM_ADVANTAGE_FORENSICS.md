# LiteLLM advantage forensics

## Observation

Q2: LiteLLM native 82/160, direct native 52/160, Baton native 52/160. 33 tasks
LiteLLM-only, 3 native-only (p?2.3e-7).

## Transcript evidence

First assistant tool-call argument escaping class:

| Baton / LiteLLM | Tasks |
|---|---:|
| normal / normal | 113 |
| normal / none | 10 |
| none / normal | 1 |
| double-escaped / normal | 24 |
| double-escaped / double-escaped | 6 |
| normal / double-escaped | 6 |

On 24 double?normal tasks: Baton 0/24, LiteLLM 23/24. This accounts for 23 of
the 30-task aggregate gap. On 119 same-class tasks, LiteLLM 58 vs Baton 50 (+8),
so escaping is dominant but not the whole gap.

## Exact request equivalence

A loopback capture compared direct OpenAI SDK, LiteLLM `openai/`, and LiteLLM
`hosted_vllm/` for the same tool-history request. The only body difference was
LiteLLM omitting `"content": null` from the assistant tool-call message; key
order also differed. Sampling, tools, tool_choice and history arguments were
identical.

## Rendering test

Pinned Qwen template renders `content:null` and missing content to identical
bytes (SHA-256 `181e9aba...`, 928 chars). Null stripping therefore does not
change the prompt for this template.

## Escape-normalization test

LiteLLM 1.111.1 direct (`openai/`, `hosted_vllm/`) and the proxy with the Q2
config preserved a fixed double-escaped response unchanged
(`proxy_changed=false`). The reported client-side normalization is **refuted**
for this controlled path.

## Causal status

**UNRESOLVED.** The transcript correlation is real. The mechanism is not LiteLLM
request normalization and not the null-content difference on this template.
Remaining candidates: backend nondeterminism under different batching/scheduling,
an uncaptured LiteLLM path, or a harness artifact. A real-backend byte capture is
required. Do not copy LiteLLM behavior globally.
