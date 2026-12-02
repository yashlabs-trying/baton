# Executive verdict

**Validator: PASS WITH EXPLICIT LIMITATIONS. MASI safety: PASS WITH CONDITIONS. Regeneration: CORRECTED — LIVE USEFULNESS UNVERIFIED. SDK retry: PARTIALLY MITIGATED. Qualification readiness: READY FOR CONTROLLED GPU QUALIFICATION. Profile: REMAIN DISABLED.**

Phase 10.5's P0 correctness defect is fixed for the supported dialect. `$ref` siblings are now applied for 2019-09/2020-12 and absent `$schema` (ignored for draft-07), and only document-root definitions enter the resolver. The supplied P0 cases now agree with the independent oracle: 2,000 generated cases / 4,400 instances, zero mismatches. The nested `$defs` collision is gone.

The MASI gate now rests on correct semantics rather than a root-only warning check. A nested-ref schema is transformed only when its original contract is actually enforced. Remote/non-root references, `$id` base changes and unsupported keywords produce warnings; MASI abstains, and unresolved references fail closed. On the real corpus, eligibility changed from 454 to 452 of 3,000 records; the two losses are `$ref` to `#/properties/...`, deliberately unsupported.

Runtime binding is stronger but not complete: the selected backend name must match the profile, and model ID/template are checked, but actual backend version, parser flag, served template bytes and weight revision remain operator assertions. The profile cannot auto-promote.

Native regeneration now clears stale `RawBody` and rebuilds from the modified IR; a two-attempt capture contains `"tool_choice":"required"` on the second request. Model-tool-call 502s now carry `X-Should-Retry: false`; openai-python 3.19.2 drops from 3 physical requests to 1 for that tested case. Other clients may not honor the header.

Local status: 731 passed, 0 failed, 6 benchmark-gated skips; race pass; ProviderBench 803/805 with 2 explicit unsupported; 1,000 transformation cases pass; 2,000 oracle cases pass; fuzz 966,265 schema + 1,284,875 MASI executions pass. No GPU, hosted API, Composio or paid resource was used.

**Proceed to Phase 10.7 only with the corrected proxy, an external runtime attestation and this frozen candidate. Do not claim broad MASI intelligence or LiteLLM superiority.**
