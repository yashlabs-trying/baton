# Live test preparation (not run)

No live test was executed: GPU rental, AICredits and Composio spending are not authorized. Each prepared test lists what it measures, its cost, and the rule for promoting a result.

## H-13-01
- Claim: Gemini accepts parametersJsonSchema for the 128 Composio schemas that closed_objects still refuses (non-null anyOf, oneOf, map additionalProperties, type unions).
- Test: send each tool once with tool_choice none through the Gemini adapter using parametersJsonSchema; record HTTP status and error per schema
- Cost: one small request per schema
- Promotion rule: promote per model only if every schema in a sample of >= 100 is accepted

## H-13-02
- Claim: Gemini honours a closed_objects-relaxed schema well enough that strict validation rarely fails (models seldom emit undeclared properties).
- Test: replay 200 Composio tasks with closed_objects on; count validation failures due to additional properties
- Cost: ~200 tasks
- Promotion rule: default-on only if additional-property violations < 0.5% and no accuracy loss vs exact-only

## H-13-03
- Claim: Gemini's handling of OpenAPI nullable inside these schemas produces nulls that Baton then rejects.
- Test: targeted prompts on the 142 nullable-bearing schemas; count null emissions and validation outcomes
- Cost: ~142 requests
- Promotion rule: decide authoritative dialect with the owner

## H-13-04
- Claim: vLLM KV events give exact prefix residency and improve routed TTFT over Baton's observed-cache affinity.
- Test: 2 vLLM replicas with enable_kv_cache_events; compare affinity vs event-driven residency on the Phase 11 agent trace
- Cost: GPU hours
- Promotion rule: only as an optional component, never a mandatory transport

## H-13-05
- Claim: Gateway-added latency reductions hold on a real network and with a real vLLM backend.
- Test: repeat the size sweep against a vLLM pod with the same payloads
- Cost: GPU hours
- Promotion rule: report as measured

## H-13-06
- Claim: Flushing the response before session recording reduces client latency for store-enabled deployments without affecting loop detection in practice.
- Test: A/B with concurrent-turn agents; compare repeated-call signal counts
- Cost: local
- Promotion rule: owner decision
