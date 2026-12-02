# Phase 2 — Competitive Gap Analysis

Date: 2026-11-29. This extends the Phase 0 research with the live Phase 1.5 findings. It
is a decision document, not a feature list.

## 1. Pinned systems

| System | Pin / evidence |
|---|---|
| vLLM source | commit `e3844846` (2026-09-29), local checkout |
| vLLM live | 0.34.0, Qwen2.5-7B-Instruct-AWQ, RTX 2000 Ada |
| SGLang | commit `bad4ba9eba` (2026-09-27) source only |
| SGLang Model Gateway | vendored `sgl-model-gateway` source only |
| LiteLLM, Envoy AI Gateway, llm-d | docs/issues reviewed; no live run |
| llama.cpp | 0.3.38 CPU |
| OpenCode | 1.19.0, one verified task |
| Codex CLI | 0.164.0 installed; not run |
| Claude Code | not installed in this environment |

## 2. What competing systems already do

- **vLLM/SGLang**: OpenAI-compatible surfaces, native tool parsers, structured
  generation, cancellation; many model-specific parsers. Neither validates generated
  arguments against the request tool schema in the chat path.
- **SGLang Model Gateway**: multi-worker routing, health, cache-aware prefix-tree
  policies, retries/breakers. It is a router; it does not implement a pre-delivery
  schema/repair contract.
- **LiteLLM**: provider breadth, budgets, retries/fallbacks. Streaming retries stop after
  output; it does not perform schema-aware repair.
- **Envoy AI Gateway / llm-d**: Kubernetes traffic management, quotas, cache/load-aware
  EPP routing. They do not parse or validate host-side tool streams.
- **llama.cpp**: raw completions and tool handlers; documented weaker compatibility.
- **Agent clients**: OpenCode/Claude Code/Codex each impose protocol-specific
  requirements; no universal gateway support is guaranteed.

## 3. Does anyone already do Baton-style bounded recovery?

No reviewed project documents a pre-delivery contract that:
1. buffers a tool-call candidate,
2. validates it against the request schema,
3. performs a bounded retry with a defect-specific instruction before exposing bytes.

Individual clients can implement retries, and LiteLLM can retry whole requests, but they
do not combine schema validation with a bounded pre-commit retry. This is a **narrow,
evidence-backed difference**, not a claim that recovery itself is novel.

## 4. Gap that matters most (Phase 1.5 finding)

The controlled GPU experiment rewrote the Phase 1 story:

| Condition | Success |
|---|---:|
| Native / Baton native / direct raw / raw without recovery | 40/50 |
| Direct raw + R4 instruction | 48/50 |
| Baton raw + R4 | 47/50 |

The gain is **recovery-attributed**. Native vLLM hides a malformed single-quoted call as
content; raw exposes it; one bounded retry recovers it. Parser and generation differences
are not the cause. Baton's real value is the validated commit boundary plus bounded
recovery when the malformed bytes are visible.

## 5. Implications for Phase 2

1. Implement Anthropic and Responses as **protocol boundaries over the same engine**, not
   new pipelines.
2. Use native parsers where reliable; raw only where visibility is necessary.
3. Do not add a universal parser; add a second family as a native-only profile until a
   raw renderer is byte-verified.
4. Recovery is expensive; prevent where a supported native constraint exists, and measure
   cost on sealed tasks.
5. No claim of SGLang or cross-family superiority without live runs.

## 6. Unverified / blocked

- No live SGLang, SGLang Model Gateway, Claude Code, or Codex run.
- No second-family checkpoint evaluation.
- No evidence that Baton's recovery is cheaper than direct client recovery.
