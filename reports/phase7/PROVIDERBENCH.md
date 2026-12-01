# ProviderBench readiness

Code: `benchmarks/providerbench/`. Raw results:
`providerbench_local.json`, `providerbench_live_plan.json`.

## LOCAL result (executed)

```
providers=114 cases=798 pass=796 fail=0 unsupported=2 unique=105
```

| Engine | Pass | Fail |
|---|---:|---:|
| OpenAI Chat wire | 742 | 0 |
| Anthropic Messages | 6 | 0 |
| Gemini GenerateContent | 21 | 0 |
| Bedrock Converse | 6 | 0 |
| Cohere v2 | 14 | 0 |
| Ollama chat | 7 | 0 |

Two `unsupported` rows are the Anthropic and Bedrock structured-output cases.
Both protocols lack a `response_format` field and the engine rejects the request
before sending; they are not counted as passes or live-verified capabilities.

Scenarios per provider: plain chat, tools, multi-turn tool history, structured
output, streaming, streaming tools, error fidelity. Checks are independent:
method/path/query, auth header shape, required protocol fields, tool schema
location, stream signalling, credential non-leakage, and "requested parameter
was not silently dropped".

## LIVE result (preflight only, not executed)

```
ready=0 budget=$5.00 worst_case=$0.0000 within=true approved=false
```

| State | Providers |
|---|---:|
| ready (credential + model present) | 0 |
| no credentials in this environment | 12 |
| no live model configured | 92 |
| not live-capable (self-hosted/AWS) | 10 |

No paid call was made. Therefore **no provider is live_verified**, and no
provider is claimed as such. The harness enforces:

- 100 paired cases / 200 requests before retries;
- a hard `$5.00` budget with conservative worst-case pricing;
- refusal when the worst case exceeds budget;
- preflight credential and model reporting;
- execution only with both `--approve-live-spend` and
  `PROVIDERBENCH_ALLOW_SPEND=1`;
- LiteLLM comparator availability required before any spend.

Providers reached only through a gateway are not reported as live-verified.

## What remains before a real live run

1. Set provider keys and valid `sampleLiveModels` ids; confirm current prices.
2. Approve spend explicitly.
3. Run the paired cases and compare latency, CPU, memory, usage, correctness and
   actual cost for Baton and LiteLLM.
