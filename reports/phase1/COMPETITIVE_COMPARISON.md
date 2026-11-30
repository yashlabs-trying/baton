# Phase 1 — Competitive Comparison

This comparison combines protocol replay on identical bytes with a live GPU run on a
user-supplied RTX 2000 Ada (vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ). It is not a
SWE-bench-class evaluation and does not establish general competitive superiority.

## 1. Conditions

| Condition | Status |
|---|---|
| A — direct vLLM, native Hermes tool parsing | **Live: 40/50 tasks** (7B AWQ, repeatable) |
| B — direct vLLM, constrained generation | **Live: 39/50** (`tool_choice=required` first turn, 7B AWQ) |
| C — Baton pass-through, no optimization | Not shipped; validation is always on. A no-validation mode would violate the delivery invariant. |
| D — gateway-owned parser only | Exercised by the raw path; not isolated from E |
| E — parser + validation + repair | **Live: 47/50 tasks** via raw path (repeatable) |
| F — full Phase 1 with bounded recovery | **Live native: 40/50**; mock tests cover R3/R4 |

The directive's condition C was not implemented as a separate mode. This is a deviation:
a no-validation mode would expose unvalidated calls. Comparison on that axis is absent,
not favorable.

The directive's condition C was not implemented as a separate mode. This is a deviation:
a no-validation mode would violate the delivery invariant that the project is built to
demonstrate. Comparison on that axis is therefore absent, not favorable.

## 2. Protocol-layer evidence (same bytes)

| Parser | Correct | False-valid | Missed | Corpus |
|---|---:|---:|---:|---:|
| Baton (strict) | 1,227 | 0 | 0 | 1,227 labeled |
| vLLM Hermes @ `e3844846`, whole input | 1,088 | 97 | 42 | same |
| vLLM Hermes @ `e3844846`, byte-by-byte | 1,113 | 72 | 42 | same |

False-valid classes: duplicate envelope keys, duplicate argument keys, `NaN`, nested
`<tool_call>` tags, and a closing tag inside a JSON string. These are parser behaviors
at the pinned commit; the differential harness is in `benchmarks/differential/`.

Caveat: the corpus is built around Hermes syntax and strict-JSON expectations. vLLM's
own test suite may treat duplicate keys as Python-compatible behavior rather than a bug.
Baton's stance is stricter by design. This is a compatibility trade-off, not a universal
"vLLM is broken" claim.

## 3. Capability comparison

| Dimension | vLLM | SGLang | SGLang Gateway | LiteLLM | Envoy AI GW / llm-d | Baton Phase 1 |
|---|---|---|---|---|---|---|
| OpenAI Chat | yes | yes | yes | yes | yes | yes |
| Anthropic / Responses | Anthropic separate process | yes | partial | yes | yes (adapters) | no |
| Native constrained generation | yes | yes | forwards | provider | n/a | requests it; does not reimplement |
| Request-schema validation of generated args | no | no | no | no | no | yes |
| Transactional tool commit | no | no | no | no | no | yes |
| Duplicate-key rejection | Python last-wins | can emit duplicates | inherits | provider | n/a | yes |
| Post-commit regeneration guard | no gateway layer | no | no | stops after output | n/a | yes |
| Deterministic repair ledger | pythonic heuristics | per-detector | inherits | no | no | yes, structural only |
| Unknown tool handling | pass-through | silent drop by default | inherits | provider | n/a | typed error |
| Session metadata / loop observation | no | no | sticky routing | budgets | no | yes (hashes, observe-only) |
| Cache-aware routing | per-engine only | radix per-engine | prefix-tree estimate | no | K8s EPP | no (Phase 4) |
| Multi-replica scheduling | no | yes | yes | yes | yes | no |
| Live GPU evidence | engine | engine | engine | provider | infra | yes: 40/50 native, 47/50 raw (50 tasks) |

## 4. Upstream issues that motivated the design

Verified open at research time (see `docs/research/COMPETITIVE_TECHNICAL_ANALYSIS.md`
for URLs and status):

- vLLM #69331: pythonic parser streams truncated args; fix PR open.
- vLLM #45256: qwen3_coder missing closing brace.
- vLLM #53739 (open PR): parser flush cannot extend already-streamed args.
- vLLM chat serving has no request-schema validation and rewrites finish reason to
  `tool_calls` after any tool delta (`serving.py:668-778`).
- SGLang #50131: Responses API turns truncated args into `{}`.
- SGLang #52878: duplicate JSON keys only in streaming.
- SGLang #46293: MiniMax-M2 overwrites the current call across a delta.
- LiteLLM #54358 (open PR): glued-argument salvage.

These are not all-comprehensive; several issues have been fixed. The design does not
depend on any single upstream bug. It depends on the observation that the chat-serving
API has no validated commit stage.

## 5. Where Baton is not better (and does not claim to be)

- GPU throughput, batching, and kernel efficiency: engine territory.
- Provider breadth: LiteLLM.
- K8s traffic management: Envoy AI Gateway / llm-d.
- Constrained decoding implementation: xgrammar/outlines inside the engine.
- Model quality and semantic task correctness.
- Multi-replica cache-aware routing: not implemented.
- Pass-through latency: Baton adds a hop and validation/buffering; measured cost is in
  `PERFORMANCE_RESULTS.md`.

## 6. Competitive conclusion

At the protocol layer, Baton demonstrates a real, reproducible difference: it prevents
schema-invalid and structurally ambiguous tool calls from being delivered, where the
pinned vLLM Hermes parser emits them on 97/1,227 labeled cases.

On the live GPU 50-task suite, direct native vLLM and Baton native both passed 40/50;
Baton added sub-millisecond p95 overhead and no task regression. The raw path passed
47/50 in two deterministic runs. The delta is concentrated in multi-turn add-function
tasks where native vLLM returned a malformed tool call as plain text. Because a
representative raw/native prompt pair was byte-identical, the 7-task delta is **not
fully attributed** to Baton's validation; the generation divergence needs isolation.
No SGLang comparison and no general superiority claim.
