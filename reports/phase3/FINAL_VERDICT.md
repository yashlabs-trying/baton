# Phase 3 — Final Verdict

Date: 2026-11-29.

## Verdicts

| Dimension | Verdict | Evidence |
|---|---|---|
| Architecture simplicity | **GO** | single monolith, +1,335 LOC for 2 protocols + session failure field; 0 deps/services |
| Code quality | **GO** | tests/vet/race pass; no duplicate execution pipeline |
| OpenAI Chat compatibility | **GO** | preserved tests + live evidence |
| Anthropic Messages | **CONDITIONAL GO** | implementation/conformance; no real Claude Code |
| OpenAI Responses | **CONDITIONAL GO** | implementation/conformance; no real Codex |
| OpenCode | **CONDITIONAL GO** | 1 verified live task; no multi-task suite |
| Claude Code | **BLOCKED** | not installed/tested |
| Codex | **BLOCKED** | installed, not configured/tested |
| vLLM integration | **GO** | live 0.34.0, 50-task causal matrix |
| SGLang integration | **BLOCKED** | OpenAI-compatible profile only |
| Cross-model generalization | **BLOCKED** | Qwen only; Llama profile untested |
| Tool-call reliability | **GO** | 1,227 fixtures, 0 false-valid; live safe rejection |
| Recovery correctness | **GO** | 10 R4, 1 R5, no invalid delivery, pre-delivery bounded |
| Streaming integrity | **GO** | fragmentation/equivalence + protocol event tests |
| Session intelligence | **CONDITIONAL GO** | hashes/turns/signals/failure codes; no inference of intent |
| Failure prevention | **NO GO** | not implemented/validated |
| Recovery-cost optimization | **NO GO** | no cheaper intervention validated; target unmet |
| Execution efficiency | **NO GO** | 47/50 at 2.26 vs native 40/50 at 2.16; direct+recovery 2.25 |
| GPU efficiency | **INCONCLUSIVE** | service elapsed only; no GPU-active/prefill split |
| Gateway overhead | **GO** | +0.54–1.06 ms p95 (Phase 1.5) |
| Competitive superiority | **CONDITIONAL NO** | ties native; one task behind direct+recovery |
| Security | **CONDITIONAL GO** | existing limits/auth/allowlists; no new client auth tests |
| Production readiness | **NO GO** | single node, no HA/RBAC/scale validation |

**Overall Phase 2/3: CONDITIONAL GO.** Universal protocol surface exists at the HTTP
boundary; SGLang, Claude Code, Codex, second-family, and sealed evidence remain blocked.

## Combined dashboard

| Dimension | Phase 1 | Phase 1.5 | Phase 2 | Phase 3 |
|---|---|---|---|---|
| Verified task success (7B) | 47/50 raw | 47/50 raw; 40 native | same | same |
| GPU-s/success | 2.27 | 2.26 | 2.26 | 2.26 |
| Strongest baseline | 40/50, 2.16 | 48/50 direct+R4, 2.25 | same | same |
| Gateway p95 overhead | 0.54–1.06 ms | same | not remeasured | not remeasured |
| Recovery attempts | unreported | 10 R4 | 10 R4 | 10 R4 |
| Production deps | 2 | 2 | 2 | 2 |
| Production LOC | ~8.6k | 8.5k | 9.2k | 9.8k |
| Verified agents | OpenCode 1 | same | same | same |
| Verified models | Qwen 0.5B/7B | Qwen | Qwen | Qwen |
| Verified backends | vLLM, llama.cpp | vLLM | vLLM | vLLM |

## What is actually proven

- Baton native matches direct vLLM on clean 7B traffic with sub-2 ms overhead.
- Baton detects malformed raw tool calls and its bounded R4 recovery converts 7/10
  affected tasks into verified successes.
- Direct raw with the same recovery reaches 48/50; Baton is slightly behind on this
  development corpus.
- The success gain costs ~5–6% more GPU-seconds per success; the efficiency target is not
  met.
- Parser/validation/generation do not explain the gain; recovery does.

## Next work (GPU-gated)

1. Sealed 25+ tasks, frozen before changes.
2. SGLang and SGLang Model Gateway live comparison.
3. Second model family (Llama 3.1 8B AWQ) live run.
4. Claude Code and Codex real-client compatibility capture.
5. Recovery-cost experiment: native constraints or restricted repair, with sealed
   validation, targeting <2.26 and ideally <1.85 GPU-s/success without success loss.

No paid resources were started by this work. GPU access was blocked: one pod was
released, one SSH endpoint timed out, and the latest pod exposed Jupyter but not SSH and
required an unavailable token. A reachable GPU shell is required for the blocked items.
