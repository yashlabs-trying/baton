# Final repair plan (ordered)

Nothing below was implemented during qualification (the brief forbids broad
changes during qualification). Each item names the acceptance test that would
close it.

| Order | ID | Problem | Change | Size | Acceptance test |
|---|---|---|---|---|---|
| 1 | R-1 (F-1, P1) | Strict mode turns an invalid model tool call (`unknown_tool`, `schema_invalid`) into a terminal HTTP 502; Direct delivers the call and the agent can recover. | Add an explicit per-deployment choice for invalid calls: `reject` (today), `deliver` (pass the call through unchanged, mark it in `X-Baton-Invalid-Calls` and the log), and keep `regenerate` (existing `reliability.regeneration`). When rejecting, use a status that says the model output was invalid (e.g. 422 with `code: invalid_model_output`), not 502. Default for agent profiles: `deliver`. | Small, contained to the reliability/response path | Re-run Phase B arms C/D and Phase E k8/k16: 0 gateway errors from model output, task outcomes ≥ current; the 18 recorded events replay as delivered calls with the header set |
| 2 | R-2 (doc) | Release notes must state what strict mode does today. | Document F-1 behaviour and the escape-repair scope before launch, whatever happens to R-1. | Docs only | Release notes reviewed against `CLAIMS_ALLOWED.md` |
| 3 | R-3 (F-2, P2) | Backend deadline after dispatch returns 502 `timeout`. | Map to 504 Gateway Timeout; keep `X-Baton-Dispatch: dispatched_unknown`. | One status mapping | G3 returns 504; abort still observed upstream |
| 4 | R-4 (F-8, P2) | ASC-001 (twelve 502s) is unattributed. | Re-run the original championship topology (SSH `-L` tunnel) with `transport_trace`, tunnel `-v` logging and vLLM metrics, interleaving a Direct-over-tunnel control. | GPU time only, no code | Each 5xx attributable from per-request records |
| 5 | R-5 (F-4) | Escape repair falsely changes single-line prose/comments mentioning `\n`. | Do **not** tighten by escape count (removes 10 of 12 live wins). Options to evaluate on a new held-out corpus: require the target path to have a code extension *and* the decoded text to parse (e.g. Python `ast`, JSON) where a parser is available; or scope to `write_file` calls whose path is a new file. | Small | 0 false repairs on a fresh held-out corpus, live wins retained (Phase B D = E ≥ 32/60) |
| 6 | R-6 (F-5) | Tool selection retention below 99%. | Make k16 the default `k`; raise `min_tools` so selection does not engage where the full catalog fits comfortably (≥ 50, from the 20-tool k8 losses); evaluate a hybrid (BM25 + tool-name exact match from conversation) on the multi-tool subset. | Config + small | k16 retention ≥ 99% at 100 tools on BFCL; no paired loss vs full catalog at sizes that fit the context |
| 7 | R-7 (F-3, P3) | Per-tenant limit returns 503. | Return 429 with `Retry-After` for per-tenant limits; keep 503 for global overload. | One status mapping | G6 returns 429 |
| 8 | R-8 (F-11) | Verifier needs user namespaces. | Document; optionally add a gVisor/`runsc` or container-based sandbox backend that keeps the fail-closed rule. | Small | Phase B can verify on the GPU host |

Not on the list on purpose: any performance work. Live inference showed no
gateway bottleneck for Baton at c ≤ 32 on this hardware.
