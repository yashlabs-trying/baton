# Executive verdict

**Phase 8.5: PASS WITH CONDITIONS. Phase 9 causal: INCONCLUSIVE / GPU-BLOCKED.**
Additional spend ?0.0105; no GPU; no Composio paid tools.

Confirmed:
- Phase 8 Responses outbound works live on AICredits for text, streaming and a tool call.
- Gemini strict rejection prevents silent schema weakening; union case rejected before upstream.
- **Frozen Phase 8 allowlist is not wired on the OpenAI Chat path** (`gateway.go` still called strict decoder). A one-line qual4 build fixed it; allowed `foo` then passed Baton, denied `bar` still 400.
- OpenAI SDK retried a Baton model-tool-call 502 **3 times** with max_retries=2; metadata does not stop SDK retry amplification.
- Q2 causal gap remains unresolved; no GPU.

Verdict: fix the two Phase 8 defects before any industrial claim. GPU campaign is prepared but not run.
