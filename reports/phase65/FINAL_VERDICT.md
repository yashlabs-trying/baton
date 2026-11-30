# Phase 6.5 final verdict

Date: 2026-11-30. Repository `C:\Users\yashs\baton-phase6-5`, branch
`feature/phase6.5-competitive-optimization`, base `133bd40`. No GPU was used.
The previous GPU evidence was read-only and unmodified.

## 1. Which LiteLLM weaknesses were reproduced locally?

| Weakness | Reproduced? | Evidence |
|---|---|---|
| W1 index-less streamed tool calls merge into invalid JSON | **Yes** | LiteLLM B: 2 calls, 0 valid over 2 requests; same upstream via goref gives 4 valid |
| W2 multiplicative retries (9 attempts) | **Yes** | LiteLLM C + SDK default: 9 attempts, 15.15 s for one dead call; 3 attempts at SDK 0 |
| W3 Retry-After hidden/renamed | **Yes** | 429 carried `llm_provider-retry-after` only in the round-2 harness; Baton now forwards `retry-after` |
| W4 no admission, goodput collapse | **Yes** | 20.6 streams/s peak → 0 at c=500; open loop 2,400/s → 0 ok/s |
| W5 ~19 ms CPU/request Python path | **Yes** | 19.8 CPU ms/req, 16.9 ms p50 c=1, 519 MiB RSS |
| W7 Rust gateway declines agent traffic | **Yes** | 200 non-stream/no-tools; 501 for tools/stream/stream+tools |
| W9 native supply-chain attestation | Not re-tested | Wheel hash recorded; commit SHA unverifiable here |
| SSRF exploit / truncation hidden / cancellation leak | Not reproduced (consistent with round 2 non-weaknesses) | Not claimed |

## 2. Which were already handled by Baton?

- Transactional tool-call commit; no delivery before validation.
- Bounded admission with explicit rejection (now 503 + Retry-After).
- Client cancellation propagation.
- Terminal-stream detection (`backend_stream_incomplete`).
- Tenant-scoped auth, body/tool/schema limits, no prompt persistence.
- One recovery concept, no provider fallback chains, no Python control path.

## 3. Which Baton defects were fixed?

1. **Index-less streamed tool calls** were merged into one slot and failed 502.
   Slots are now assigned by id, verified by 10,000 fragmentation cases.
2. **Upstream 429/500/503 were converted to 502**, losing the class and
   Retry-After. Pre-delivery errors now preserve the upstream class and hint.
3. **Broad R4 was enabled by default** despite 0 gain / +7.739 s / 3 gateway
   errors in sealed evidence. Regeneration is now opt-in; configs default off.
4. **Two retry layers could stack.** Regeneration plus backend retries are now
   mutually exclusive at startup.
5. **Python-style single-quoted JSON arguments** were not repairable. A restricted,
   bounded converter repairs all five recorded fixtures and the raw path.
6. **Session IDs were not tenant-scoped** for storage/budget; now HMAC-scoped.
7. **Upstream URLs could appear in client errors**; now redacted.
8. **Malformed native content tool envelopes are still not recovered** (F path);
   documented, not silently claimed.

## 4. Where does Baton outperform LiteLLM under matched CPU conditions?

- Tool-call integrity: no merge corruption where LiteLLM corrupts.
- Error fidelity: 429/5xx and Retry-After preserved; LiteLLM renames/hides.
- Recovery amplification: 3 attempts (SDK only) vs 9; 1.3 s vs 15.2 s.
- Overload: ~98% of peak goodput at 4x offered load with bounded p99; LiteLLM
  collapses to zero.
- Resource efficiency: 0.19 CPU ms/request and 17 MiB vs 19.8 ms and 519 MiB.
- Long sessions: 2.6 s / 39 MiB vs 29 s / 533 MiB for 20x60 turns.
- Deterministic single-quote repair without an extra model call.

## 5. Where does Baton still lose?

- Byte-preserving transparent path: Baton re-encodes, so goref is faster on large
  bodies (41.6 vs 19.0 req/s at 4 MiB, 95 vs 149 MiB RSS).
- Streaming CPU: 2.61 vs 1.56 ms/stream at c=500 (goodput comparable).
- Native content-envelope recovery (F) and early context rejection are absent.
- Prefix-affine routing / multi-replica KV locality is absent.
- Provider breadth and governance are outside scope; LiteLLM leads there.
- LiteLLM may close the raw-overhead gap if its Rust streaming/tools path ships.

## 6. What remains unverified on real inference?

- GPU task success after the tool repair; the five addfn tasks are now
  development-visible and cannot be sealed evidence.
- GPU-seconds per verified success, prefill/cache reuse, multi-replica routing.
- Real Claude Code/Codex/SGLang/second-family compatibility.
- LiteLLM source-commit equivalence (GitHub unreachable; wheel hash recorded).
- Long (12–15 h) soak and sealed championship tasks.
- Slow-client write deadlines and live TLS failure modes.

## 7. Is the five-hour qualification ready?

**Structurally yes; execution no.** Correctness, security, recovery, streaming,
retry, overload, session and overhead instrumentation are ready and locally
calibrated. The remaining blockers are external: a shared live backend, a verified
LiteLLM installation/task environment, a frozen real qualification task manifest,
and GPU authorization. The CPU block can run now. Qualification must include
direct and recovery-disabled arms so recovery is causally attributed.

## 8. Acceptance gates

| Gate | Result |
|---|---|
| Critical local correctness/security tests | **pass** (`go test`, `-race`, BatonBench local) |
| Actual Baton in independent harness | **yes** |
| Matched LiteLLM baseline | **yes** (wheel-pinned; commit unverified) |
| Repair verified on development fixtures | **yes (5/5)** |
| Originally valid outputs preserved | **yes** (converter declines valid JSON; negative control unchanged) |
| Recovery budgets enforced | **yes** (one layer; off by default) |
| Gateway errors explained/resolved | **yes** for status mapping; native F documented |
| Streaming integrity | **yes** (10,000 cases) |
| Overload bounded | **yes** (~98% peak, explicit 503) |
| No unexplained performance regression | **yes** (overhead/CPU improved; large-body gap explained) |
| Five-hour manifests and commands ready | **CPU ready; GPU/task partition blocked** |

## Verdict

**Phase 6.5: CONDITIONAL GO.** The evidence-driven P0 repairs are verified
locally, actual Baton is in the independent harness, and the measured CPU
comparison is reproducible. The remaining qualification blockers are external
resources and a frozen real-task manifest, not unaddressed local implementation.
