# Context and session intelligence

## Session identity without agent changes

`sessions.identity_headers` (ordered list) and `sessions.agent_headers: true` (appends `X-Claude-Code-Session-Id`, `Session-Id`, `X-Session-Id`). Precedence: `X-Baton-Session-Id` → `metadata.session_id` → configured headers. Values must match `^[A-Za-z0-9._:-]{1,128}$` and are scoped with the existing tenant HMAC, so the same id under two tenants never aliases. Credential headers are rejected at config load. Off by default.

## Bounded state

`internal/affinity.Table`: 16 shards, fixed-capacity LRU, idle TTL, free list; fixed-size `Entry` (turns, last replica, last observed prompt tokens/bytes, learned bytes-per-token, cached tokens, prefix hashes). Measured **121.4 B retained heap per session** at 100k sessions; **0 allocations** in steady state; soak: 200k distinct sessions against a 4,096 cap → max tracked 4,096, heap flat (+0.17 MB). No prompt text or raw identifier is stored.

## Token accounting

Prompt tokens are close to affine in content bytes (fixed template/tool overhead + marginal rate). The estimate anchors on the backend's own `prompt_tokens` for the session's last turn:

- `session_calibrated`: `observed + Δbytes / learned_rate` (rate learned from two consecutive observations, clamped 1–16 B/token)
- `session_anchored`: same with 4 B/token until learned
- `byte_heuristic`: `bytes/4` before any observation

Only backend-sourced usage calibrates. Accuracy on **real vLLM counts** (Phase 10.7 captures, Qwen2.5-7B-AWQ, 354 requests / 166 sessions, each turn estimated before its count is revealed):

| Source | n | MAE | p50 | p90 | max |
|---|---:|---:|---:|---:|---:|
| byte_heuristic | 166 | 54.15% | 52.81% | 57.38% | 57.64% |
| session_anchored | 159 | 8.50% | 8.51% | 10.08% | 14.19% |
| session_calibrated | 29 | 2.75% | 0.65% | 6.42% | 18.56% |

The legacy 16 B/token figure is a valid lower bound (0 violations) but not an estimate. Most sessions here are 2–3 turns, so the calibrated sample is small; H11-4 asks for 20+ turn sessions on GPU.

## Signals (advisory; `context.mode: observe`)

`X-Baton-Context-Estimate` (+`-Source`), `-Remaining` (limit − estimate − max_tokens), `-Tool-Share`, `-Growth-Bytes`, `X-Baton-Prefix-Stable` / `-Change`, `X-Baton-Cache-Last-Observed` (`cached/prompt` of the previous turn, observed), `X-Baton-Session-Key-Source` (`session|inferred_session|prefix_group`). Nothing is deleted, summarized or reordered. No claim is made that these signals improve model intelligence.

## Cache versus context reduction

Not executed (no GPU). The simulator's S7 (small cache) shows reuse collapsing for every policy when KV capacity is short, which is the regime where context reduction could pay; any context-changing optimization stays opt-in and requires real-task validation.
