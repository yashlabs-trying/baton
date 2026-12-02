# Provider-managed prompt caching

Current provider behaviour (retrieved 2026-12-02; see `source_research_manifest.json`):

| Provider | Activation | Minimum | Lifetime | Usage reporting | Billing |
|---|---|---|---|---|---|
| OpenAI | automatic; `prompt_cache_key` improves routing; `prompt_cache_retention` (`in_memory`, `24h`) | 1,024 tokens (strict for GPT-5.6+; 1,024–2,048 earlier) | model-dependent | `usage.prompt_tokens_details.cached_tokens` | discounted cached input |
| Anthropic | `cache_control` on blocks or top-level automatic | model-specific | 5 min default, 1 h option | cache read/creation token fields | writes 1.25× (5 m) / 2× (1 h), reads 0.1× |
| Gemini | implicit on 2.5+; explicit `cachedContents` | 2,048 (2.5) – 4,096 (3.x) | explicit default 1 h | `cached_content_token_count` | discounted |

## Baton today

- OpenAI Chat: `prompt_cache_key`, `cache_salt`, `safety_identifier` are **rejected** unless allowlisted; allowlisted fields survive only on the raw path. Responses API parses `prompt_cache_key`. Part-level `cache_control` is accepted on Chat.
- Anthropic → OpenAI translation drops `cache_control`.
- Usage: Baton already parses OpenAI `cached_tokens` and Anthropic cache read/creation counts into its IR, with an explicit "observed" flag.

## Phase 11 decision

Not implemented: provider hint pass-through for universal providers needs per-provider semantics and tests, and Phase 11 had no hosted-provider budget to verify any of it. Rules recorded for that work: never apply one provider's cache-control semantics to another; never invent parameters; account discounted cached tokens separately from GPU compute saved. Ranked #16–17 in the backlog.
