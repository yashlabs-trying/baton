# Phase 8 final verdict

**Local engineering: PASS WITH CONDITIONS.** No GPU, no paid calls.

15 answers:
1. Fixed: Gemini silent constraint loss -> explicit rejection; missing Responses outbound; unknown-field policy; tool-error diagnostics.
2. Added: Responses engine/provider (experimental), allowlisted extensions, actionable headers.
3. Simplified: no new layer; MCP/tools stay external.
4. Industrial blockers: Gemini rejects 382/1000 schemas; Responses not live; unknown-field config; no real tool/MCP; GPU.
5. Gateway-controllable failures: invalid tool args/schema, protocol corruption, unknown fields, retry budgets.
6. Agent success mechanisms: history representation/escaping, Q2 causal; not yet validated.
7. Cost mechanisms: selective transform, schema cache/selection, context; only selective transform is implemented.
8. GPU: Q2 escaping, history effect, context ladder.
9. Hosted: Responses outbound, allowlist, Gemini policy, cheap profiles.
10. Local benefits: 0 conformance mismatches, 803 ProviderBench passes, strict schema safety, no regression.
11. Hypothetical: agent/cost improvements, MCP value.
12. Complexity: +2 files, +0.22% binary, no new deps.
13. Gateway efficiency: no material regression.
14. Experimental: Responses outbound, history encoding, escape repair, allowlist.
15. Ready for targeted qualification: **yes, locally**; not championship/live.

Reports in `reports/phase8/`; evidence in `evidence/`.
