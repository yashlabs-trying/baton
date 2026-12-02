# Agent execution and waste research

## What agents already send (source-verified)

| Agent | Session identity | Cache hints |
|---|---|---|
| OpenCode (`8b3bb7dda472`) | `x-opencode-session-id`, `x-session-affinity`, `X-Session-Id` on every request | `prompt_cache_key` only where the provider is known to accept it (off by default for strict providers); `cache_control` parts |
| Codex (`d62166e0c830`) | `session-id`, `thread-id` headers | `prompt_cache_key` (Responses) |
| Claude Code (docs) | `X-Claude-Code-Session-Id`, `X-Claude-Code-Agent-Id` | Anthropic `cache_control` |

Baton previously read none of these. Phase 11 adds `sessions.agent_headers`.

## Conversation growth (real data)

Phase 10.7 captured 354 requests across 166 sessions on Qwen2.5-7B-AWQ. Real `prompt_tokens` versus Baton's content-byte count show a large fixed overhead (chat template + tool rendering) plus a near-linear marginal rate; a pure 4 B/token rule underestimates by ~54% on these short sessions. The JetBrains study reports observations as about 84% of an average SWE-agent turn and roughly halved cost from observation masking (external, not reproduced).

## Where agent computation goes, and what a gateway can do

| Waste | Evidence | Gateway lever |
|---|---|---|
| Re-prefilling the growing history on a cold replica | simulation: 44–53% reuse without affinity vs 92–93% with cache_load | placement (implemented) |
| Client-side prefix breaks (timestamps/dynamic text in system prompt, tool reorder) | external evidence ("Don't Break the Cache") | detect and report (implemented); never rewrite |
| Cross-tenant cache sharing | timing-leak literature | `cache_salt` (implemented) |
| Retry amplification | 6 physical requests per failing request | one retry layer (implemented) |
| Inference after client cancellation | released in ~0.1–0.7 ms | already correct |
| Repeated identical tool calls | existing session signals | existing |
| Large tool results | 84% observation share (external) | advisory share signal; masking needs agent authorization |
| Read-modify-write failures (model writes without reading) | Phase 10.7 general partition | agent/model level, not gateway |
