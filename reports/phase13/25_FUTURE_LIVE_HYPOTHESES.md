# Future live hypotheses

| id | claim | why unverified |
|---|---:|---:|
| H-13-01 | Gemini accepts parametersJsonSchema for the 128 Composio schemas that closed_objects still refuses (non-null anyOf, oneOf, map additionalProperties, type unions). | requires paid Gemini calls |
| H-13-02 | Gemini honours a closed_objects-relaxed schema well enough that strict validation rarely fails (models seldom emit undeclared properties). | requires live tool-calling runs |
| H-13-03 | Gemini's handling of OpenAPI nullable inside these schemas produces nulls that Baton then rejects. | requires live calls |
| H-13-04 | vLLM KV events give exact prefix residency and improve routed TTFT over Baton's observed-cache affinity. | requires GPUs and a ZMQ subscriber |
| H-13-05 | Gateway-added latency reductions hold on a real network and with a real vLLM backend. | local loopback only |
| H-13-06 | Flushing the response before session recording reduces client latency for store-enabled deployments without affecting loop detection in practice. | semantic trade-off |
