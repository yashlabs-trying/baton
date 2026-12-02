# LiteLLM comparative analysis

## Versions

- Compatibility captures: LiteLLM **1.83.14-stable** (supplied research).
- Q2 GPU proxy: LiteLLM **1.111.1**.
- Q3 local probes and performance: LiteLLM **1.111.1** installed in an isolated
  venv, exercised against loopback mocks. No paid call.

## Q2 result to explain

| Arm | Success |
|---|---:|
| Direct native | 52/160 |
| LiteLLM native | **82/160** |
| Baton native | 52/160 |
| Direct raw | 52/160 |
| Baton raw | 78/160 |

## Transcript analysis (read-only, frozen Q2 evidence)

First assistant tool-call arguments, classified for doubled escapes:

| Baton native / LiteLLM native | Tasks |
|---|---:|
| normal / normal | 113 |
| normal / none | 10 |
| none / normal | 1 |
| **double-escaped / normal** | **24** |
| double-escaped / double-escaped | 6 |
| normal / double-escaped | 6 |

On the 24 double→normal tasks: Baton **0/24**, LiteLLM **23/24**. This explains
23 of LiteLLM's 30-task advantage in the transcript record. Among 119 tasks with
the same escaping class, LiteLLM is 58 vs Baton 50 (+8), so escaping is the
dominant but not sole correlate.

## Exact request equivalence

A loopback capture compared the same non-streaming request with tool history via:

- direct OpenAI SDK,
- LiteLLM `openai/`,
- LiteLLM `hosted_vllm/` (Q2 shape).

The only body difference was that LiteLLM **omits `"content": null`** from the
assistant tool-call message (key order also differs). Temperature, top_p,
max_tokens, seed, tool_choice, tools and argument history were identical.

Rendering the pinned Qwen template with `content:null` versus missing content is
**byte-identical** (SHA-256 `181e9abab509e76723547fc664b09def8acb22410aac06306194cd6cd7cb9ebc`,
928 bytes). Therefore null stripping does not explain a prompt difference.

## Escape-normalization hypothesis

Q2 reported that LiteLLM normalises vLLM's double-escaped JSON. A controlled
LiteLLM 1.111.1 probe returned a fixed upstream response whose argument string
contained two backslashes before `n`:

- Direct client: unchanged.
- LiteLLM direct (`openai/` and `hosted_vllm/`): unchanged.
- LiteLLM 1.111.1 proxy with the Q2 `hosted_vllm` config: unchanged
  (`proxy_changed=false`).

Therefore **the reported client-side normalization is not reproduced**. The Q2
transcript difference is real, but its cause is not a portable LiteLLM
serialization behaviour. The remaining plausible explanation is backend/model
generation variation under the Q2 run (batching/scheduling) or a path not
captured by the frozen evidence. A GPU re-run with byte-level upstream request
and response capture is required before claiming causality.

## What is portable LiteLLM advantage

- Q2 raw-vs-native difference: not LiteLLM; it is protocol/history representation.
- Q2 LiteLLM-vs-native difference: unresolved after this analysis, not safely
  attributable to a specific LiteLLM transform.
- Q3 proxy overhead: LiteLLM 1.111.1 is 25–57× slower than Baton at 1 KiB–4 MiB
  and ~600 MB RSS; this is gateway-specific, not protocol configuration.

## Decision

Do not copy LiteLLM's parent/escaping behaviour globally. Keep the new
double-escape correction explicit, allowlisted and off by default. Keep history
encoding a per-profile experimental option. Test both as GPU arms after a
proper causal capture.
