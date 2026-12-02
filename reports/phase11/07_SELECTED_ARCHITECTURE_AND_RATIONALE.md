# Selected architecture and rationale

## One lifecycle, one new hook

```
admit ──► strict decode ──► ToAgentIR ──► prepare
                                           ├─ model resolution, Registry.ForModel (replica Pool is a Backend)
                                           ├─ limits, tool allowlist
                                           ├─ session identity  (X-Baton-Session-Id | metadata | agent headers) → tenant HMAC
                                           ├─ budgets, context observation (existing)
                                           ├─ observeExecution  [NEW, no-op unless context.mode=observe or a pool]
                                           │     ShapeOf(IR) → session/prefix-group key → bounded table
                                           │     → estimate + signals (headers) → Pool.Place (pinned)
                                           └─ MASI (unchanged; sees the client's bytes)
        attempt loop (unchanged) ──► Backend: Pool → OpenAIBackend → +cache_salt (last member) → Transport (+1 physical attempt)
        validation against the original contract (unchanged)
        finishTurn ──► recordExecution: backend-sourced usage + replica → table
```

Route selection happens before MASI; the pool only forwards raw bytes if **every** replica would, so a transformed body is never sent to a replica that re-encodes. All replicas must share model, weights, template, parser and engine version (configuration contract; Baton cannot observe it).

## Selected mechanisms and the admission test

| Question | Session identity | Context signals | Replica placement | Tenant isolation | Attempt accounting |
|---|---|---|---|---|---|
| Problem | agents' sessions invisible | no usable token accounting | one backend per model | shared KV across tenants | hidden, multiplied retries |
| Frequency | every agent request | every request | every multi-replica request | every multi-tenant request | every transport failure |
| Existing code sufficient? | no | no | no | no | partly |
| Work saved | enables the rest | — (advisory) | re-prefill (simulated) | — (security) | 3 of 6 requests in the failure case |
| Overhead | 1 header lookup | ~1.2% CPU | ~100–160 ns | 1 body copy | 1 atomic add |
| Correctness risk | low | none (advisory) | low (placement only) | low | low |
| Measured by | tests | real-count replay | simulator; GPU plan | wire tests; GPU plan | upstream hit counts |
| Abstains? | invalid ids ignored | labels source | fails open when all down | n/a | n/a |
| Disable | default off | default off | omit replicas | default off | always on (accounting) |
| Smallest viable | 1 config list | 1 hook + 1 table | Backend impl + 1 selector | 1 append | 1 counter + 1 rule |

## Rejected or deferred (why)

Exact/semantic response caching (agents need fresh output; never replay tool calls), gateway summarization/compression/cascades (adds a model or silently changes the task), KV-event subscription (new dependency and control-plane scope), schema compilation cache (not visible in profiles), heuristic tool pruning (recall risk), MASI classifier (floor-limited evidence).

## Constraints honored

No Redis, database, second transport, second runtime, policy language, unbounded cache, control plane, or learning from user traffic. No dependency added. Every mechanism is off by default and independently switchable.
