# 19 — Production architecture proposal

**Status: deliberately minimal.** The spec says to build the architecture only after discovery. No intelligence mechanism has passed Stage B, so **no new intelligence component is proposed for production now.**

## Justified today

| Change | Evidence | State |
|---|---|---|
| Stale-connection replay off by default (opt-in `stale_only`) | Reproduced duplicate inference (report 01) | Committed `9846f62` |
| Record per-attempt `cached_tokens` and an effective-request hash | Needed to measure the compute claims | Exists in 13.7 transport trace; lab capture format defined |

## Conditional designs (built only if the mechanism passes Stage D)

Each design is the smallest possible implementation. Each:
- is off by default;
- is enabled per route by explicit configuration (Level 2) or by a client-declared header (Level 3);
- keeps all state bounded;
- adds no dependencies.

| Mechanism | Level | Where | Size estimate | Overhead estimate | Abstention |
|---|---|---|---|---|---|
| Python-literal → JSON normalization (M14a) | 2 | Response path, `write_file`-like tools with a `*.json` path, after the tool-call parse | ~120 lines of Go: a literal parser restricted to dict/list/str/num/bool/None | Python prototype 0.07 ms per call; Go lower | Abstains on any lossy or ambiguous literal; logs every rewrite |
| Sticky lexical pruning with restore (T4a/T4b) | 2 | Request path; subset keyed by hash(first user turn + catalog); bounded LRU (e.g. 4,096 entries) | ~250 lines of Go: tokenizer, BM25, LRU | Python prototype: 5.3 ms first call, 1.3 ms later calls at 80 tools (includes a deep copy); Go expected < 1 ms | Never prunes below core + called tools. Restore re-issues once with the full catalog. Off for catalogs ≤ k. |
| Schema annotation compaction (G4b) | 2 | Request path | ~40 lines | Negligible | Drops only `title`/`examples`; validation uses the original schema |
| Completion contract (E1a) | 3 | Agent loop. Baton cannot see the workspace, so it cannot tell whether an artifact exists. The client declares the artifacts and checks them; the mechanism belongs in an agent SDK or MCP wrapper. | ~60 lines client-side | One extra call when triggered | One continuation at most |
| Typed `write_json` (G6b) / actionable errors (C4a) | 3 | Agent tool executor, not the gateway | — | — | — |

## What would not be built

- Observation masking under prefix caching for short-observation workloads (O04).
- MASI always-on (G7b).
- Mandatory extra LLMs (C9a).
- Multi-replica KV routing (P10a).
