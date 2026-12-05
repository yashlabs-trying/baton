# Competitive Technical Analysis

Status: Phase 0. Research date: 2026-11-28.
Gateway under construction: **Baton** (working name), Go, agent-native inference gateway.

This document records what existing systems actually implement, which failures remain
reproducible, and where a gateway can add measurable value. It deliberately separates:

- **[LOCAL]** — verified by reading pinned source checkouts on the research machine.
- **[UPSTREAM]** — verified from public issues/PRs/docs (URL recorded).
- **[REPORTED]** — plausible but not independently reproduced; must not be used as a
  marketing claim.

Pinned research checkouts (source available on the research machine):

| Project | Commit | Commit date | Notes |
|---|---|---|---|
| vLLM | `e3844846` | 2026-09-29 | dev tree, includes Anthropic `/v1/messages`, Responses API, 80+ tool parsers |
| SGLang | `bad4ba9eba` | 2026-09-27 | includes `sgl-model-gateway` (Rust router) |
| llama.cpp | n/a | 2026-09 | used via `llama-cpp-python` 0.3.38 wheels |
| Qwen2.5-0.5B-Instruct | Q4_K_M GGUF | — | local CPU reference backend |

NOTE (2026-11-29): live GPU results were later produced on a supplied RunPod; see reports/phase1/GPU_RESULTS.md. At the time of this source analysis, no GPU or CUDA runtime was available on the research machine (`nvidia-smi` absent in
Windows and WSL). All live-inference work is therefore CPU-only and explicitly marked
limited; GPU/vLLM measurements are **BLOCKED**.

---

## 1. What existing systems already solve well

A credible gateway must not duplicate these, and must not break them.

1. **OpenAI Chat Completions surface** — vLLM and SGLang both implement it thoroughly,
   including streaming usage, logprobs, `tool_choice`, parallel calls, and JSON/grammar
   constrained decoding. [LOCAL: `vllm/entrypoints/openai/chat_completion/serving.py`,
   `sglang/python/sglang/srt/entrypoints/openai/`]
2. **Native constrained generation** — vLLM (xgrammar/guidance/outlines) and SGLang
   (xgrammar/outlines/llguidance) constrain token selection, which prevents many
   malformed-JSON failures outright. A gateway should prefer this path when available
   instead of regex-parsing free text.
3. **Many model-specific parsers** — vLLM registers ~80 parsers lazily
   (`vllm/tool_parsers/__init__.py`); SGLang has ~40 detectors
   (`sglang/srt/function_call/`). Both handle Hermes/Qwen-style `<tool_call>` blocks,
   DeepSeek, GLM, Kimi, Llama, Mistral, pythonic formats, and more.
4. **Abort on disconnect** — vLLM's async engine aborts generation when the client
   disconnects; SGLang fixed router-level cancellation (upstream issues #24584 closed
   obsolete, #6280 fixed by PR #19524, v0.5.20 #35255). A gateway must propagate
   cancellation, not add a second, conflicting abort mechanism. [UPSTREAM]
5. **Reasoning extraction** — both engines ship reasoning parsers and streaming
   separation of `reasoning` / `content`. The field naming differs (`reasoning` vs
   `reasoning_content`); translation is a real compatibility task. [LOCAL]
6. **Prefix caching** — vLLM APC and SGLang RadixAttention provide per-engine KV reuse;
   SGLang Model Gateway exposes `cache_aware` routing with a prompt prefix tree
   (`sgl-model-gateway/src/policies/cache_aware.rs`). [LOCAL]
7. **Anthropic Messages** — vLLM merged `/v1/messages` (PR #22627, Oct 2025) but the
   Anthropic and OpenAI frontends are separate server processes and cannot both be
   enabled in one process; SGLang has a Messages endpoint and a stale/closed native
   gateway PR (#20566). [UPSTREAM + LOCAL]
8. **Responses API** — vLLM and SGLang both expose `/v1/responses`. [LOCAL]
9. **Structured streaming repair heuristics (pythonic only)** — vLLM's pythonic parser
   contains careful, validated repairs for unescaped control chars, nested quotes,
   leading-zero integers, Python keyword kwargs, tuples/sets, negative numbers, and
   f-strings (`vllm/tool_parsers/utils.py:573-1005`). This is evidence that native
   parsing already does non-trivial repair; a gateway claiming "we repair malformed
   calls" without schema validation and evidence capture is not differentiated.
10. **Admission control, queues, rate limits, retries, circuit breakers** — SGLang Model
    Gateway has token-bucket RL, queuing, admission, retry/backoff, circuit breaker; LiteLLM
    has virtual keys, budgets, router fallbacks. Infrastructure-grade features already
    exist at the proxy layer (though not with agent-specific semantics).

---

## 2. Verified implementation details that constrain our design

### 2.1 vLLM Hermes parser streams raw argument bytes before validation

[LOCAL] `vllm/tool_parsers/hermes_tool_parser.py`:

- `tool_call_regex = r"<tool_call>(.*?)</tool_call>|<tool_call>(.*)"` (line 38) — regex
  extraction of JSON bodies. This is precisely the pattern the Baton parser specification
  forbids as the core mechanism.
- Streaming re-parses the entire accumulated text on every delta (line 214-226) — O(n²)
  in output length for long generations.
- Tool name and arguments are extracted with regexes over JSON text:
  `"name"\s*:\s*"([^"]+)"` (line 171) and `"arguments"\s*:\s*` (line 182). A `"name"` or
  `"arguments"` token inside a string value can therefore be misinterpreted.
- Argument text is diffed against previously streamed bytes and emitted immediately
  (lines 192-202). Nothing validates that the accumulated JSON is complete or that it
  satisfies the tool schema.
- Any exception is swallowed and returns `None` (lines 272-274), so a parser failure is
  invisible to the client except as a missing delta.

### 2.2 vLLM declares `finish_reason: "tool_calls"` after any tool delta

[LOCAL] `vllm/entrypoints/openai/chat_completion/serving.py:668-669, 769-778`:

- `tools_streamed[i] = True` is set whenever the parser returns *any* tool-call delta.
- On `finish_reason == "stop"`, the server rewrites it to `"tool_calls"` if
  `tools_streamed[i]` is true.
- Consequence: a truncated/malformed call can be streamed as fragmentary arguments and
  still end with `finish_reason: "tool_calls"`. The client (agent) has no signal that the
  arguments are invalid; this is the exact failure class Baton commits to closing with
  transactional buffering in strict mode.

### 2.3 vLLM does not validate tool arguments against the request's JSON Schema

[LOCAL] Grep of `vllm/entrypoints/openai/chat_completion/serving.py` for schema handling
returns no JSON Schema validation of model-produced arguments. `jsonschema` appears only
in structured-output backend serialization (`vllm/v1/structured_output/backend_outlines.py`,
`backend_lm_format_enforcer.py`). The chat server passes parser output to the client.
[UPSTREAM] vLLM issue #69331 documents malformed argument streaming for pythonic parsers;
issue #45256 documents a dropped closing brace for qwen3_coder; PR #53739 proposes
engine-level repair but is open.

### 2.4 SGLang silently drops unknown tools by default

[LOCAL] `sglang/python/sglang/srt/function_call/base_format_detector.py:85-99`:

- `parse_base_json` logs a warning for an unknown function name and `continue`s, unless
  `SGLANG_FORWARD_UNKNOWN_TOOLS` is set. A syntactically valid tool call naming a tool the
  client did not declare is removed from the response. An agent then observes "no tool
  calls" rather than an explicit protocol error.
- The streaming path also resets state on an unknown name (lines 219-226), which can drop
  buffered arguments.
- `assert "arguments" not in obj` (line 231) assumes the model never emits both
  `parameters` and `arguments`; an assertion failure is caught by the broad `except`
  (line 342) and becomes an empty result.
- Broad `except Exception` at line 342 returns an empty `StreamingParseResult`; malformed
  input is indistinguishable from "nothing to emit".

[UPSTREAM] SGLang issue #50131: Responses API rewrites truncated/malformed tool arguments
to `{}`, causing tools to run with defaults. #52878: GLM-4.7 duplicate JSON keys in
streaming only. #46293: MiniMax-M2 overwrites the current call when one delta spans
`</invoke>`. #46293/#52878/#50131 are **open** at research time.

### 2.5 Native parsers inherit per-model edge cases by construction

Both engines implement a large matrix of model syntaxes with per-model code and tests.
This is a strength (coverage) and a weakness (each parser can violate the same global
invariants in different ways). Baton's position is not "replace 80 parsers"; it is
"enforce one validator and one delivery contract across whichever parser produced the
bytes", plus raw-generation ownership only where a backend lacks a good native parser.

### 2.6 SGLang Model Gateway cache-aware routing is a prefix-tree estimate

[LOCAL] `sgl-model-gateway/README.md:739` describes `cache_aware` as "maintains a prefix
tree of prompts to route repeat traffic" with eviction/max-tree-size tuning. It does not
receive authoritative per-block residency from the engine; it updates on traffic it sees.
This is useful but is an estimate. Baton must therefore distinguish *estimated* from
*observed* cache residency in its telemetry (we implement the schema and do not claim
observed residency without backend KV events).

### 2.7 llama.cpp server is an excellent local test backend, not a production parser

[UPSTREAM] llama.cpp's server documents "no strong claims of compatibility"; tool-call
support depends on `--jinja` handlers; unsupported tool models may silently drop tools;
there is no Anthropic/Responses surface and no auth/tenancy. For Phase 1 CPU evaluation we
use it only as a raw completion backend, with Baton owning rendering and parsing. This is
explicitly execution path 2 (gateway-owned raw generation), not a claim about llama.cpp.

### 2.8 Template drift is a real failure domain

[UPSTREAM] Hugging Face chat templates are model-specific Jinja programs; kwargs filtering
and template resolution have caused silent `tools` drops (vLLM PR #27622 merged; issue
#36907 closed). Editing `chat_template.jinja` in a cached tokenizer directory is ignored
by vLLM unless passed explicitly. Templates can also rewrite history in ways that destroy
prefix-cache reuse. Baton therefore pins a template digest in the model profile and
validates gateway-side rendering against the pinned tokenizer's reference output.

---

## 3. Gap analysis: where a gateway can win, and where it cannot

### W1. Commit contract (strong, measurable)

Native engines stream tool-call fragments before schema validation and may label the
stream `tool_calls` regardless. Baton buffers tool-call candidates in strict mode,
validates structure + JSON Schema, then commits atomically; text may stream early. This
turns "agent executes a half-written command" into "gateway returns a typed, retryable
failure or a validated call". This is a protocol-reliability advantage that exists even
when the backend parser is perfect, because the backend API has no validation stage.

**Caveat:** buffering increases time-to-first-committed-tool-call. We must measure and
report it, and keep a pass-through mode for workloads where native output is already
valid.

### W2. Cross-parser invariants and evidence (strong)

One JSON scanner with strict duplicate-key rejection, depth/size caps, truncation
classification, and schema validation applied to every parser path. Upstream parsers
differ: vLLM silently drops on exception; SGLang silently drops unknown tools and can
emit duplicate keys in streaming. A uniform validator plus a machine-readable repair
ledger is a real compatibility improvement for agents.

### W3. Raw-generation path with owned template/parser (medium)

For backends without a good Qwen/Hermes parser (llama.cpp in our environment, some MLX
setups), Baton renders the pinned template, calls raw completions, and parses with the
same validated parser. This makes small/self-hosted stacks behave like the vLLM path.
It is not superior to vLLM's native parser when that parser is correct; it is a
compatibility layer.

### W4. Agent session semantics (medium, partly novel)

Session identity, turn/tool history, repeated identical call observation, retry budgets,
and uncertain-delivery tracking are not first-class in vLLM/SGLang routers. Baton records
these without suppressing calls or inferring intent. Loop detection is observational,
never enforcement by default.

### W5. Deterministic repair with prohibitions (medium)

Upstream pythonic repair is heuristic and model-specific. Baton's repair set is smaller
and explicit: control-char escaping inside strings, trailing-comma removal, and closing
unclosed containers at end-of-stream only when no partial token is pending. Every repair
is recorded with evidence and revalidated against the schema. We do **not** guess paths,
commands, destinations, required parameters, or choose a different tool.

### W6. Cache/scheduler (future; not Phase 1 claims)

Single-node Phase 1 has one backend. Cache-aware routing requires authoritative KV events;
we implement the interfaces and measurement taxonomy but make no Phase 1 performance claim.

### What we should NOT claim

- That native vLLM/SGLang parsing is broadly broken. Several issues are parser- and
  delta-size-specific, and some are already fixed on main.
- That we improve model intelligence. We improve protocol correctness and delivery
  semantics only.
- That gateway policy replaces tool sandboxing.
- That buffering always improves latency. It trades TTFT for correctness; we measure both.
- That our scheduler beats llm-d/SGLang router on multi-replica GPU clusters; Phase 1 is
  single-process and has no GPU cluster.
- That `cache_aware` in SGLang is wrong. It is an estimate by design; the claim is only
  that estimates must be labeled as such.

---

## 4. Reproduction plan for the failures we target

Because no GPU is available, Baton reproduces the protocol layer exactly:

1. **Raw-output replay**: capture the exact text a model would emit (fixtures derived
   from upstream parser tests and hand-built adversarial cases), then feed identical bytes
   to (a) the upstream parser module executed in Python with stubs for framework types,
   and (b) the Baton Go parser. This isolates parsing from generation. See
   `benchmarks/differential/`.
2. **SSE replay**: a mock vLLM server emits the same tool-call stream as OpenAI SSE,
   including chunks split at every delimiter and at arbitrary byte offsets. Baton is
   tested for semantic equivalence between buffered and streaming modes.
3. **Live CPU inference**: llama.cpp + Qwen2.5-0.5B-Instruct with Baton-owned ChatML
   rendering and Hermes parsing. This exercises real generation, but the model is weak;
   results are labeled capability-limited and are not used to claim task superiority.
4. **GPU/vLLM evaluation**: marked **BLOCKED**. No CUDA device, no paid GPU authorization.
   The harness is included so results can be produced on a GPU host without code changes.

Fixtures are labeled by an independent expected-output file, not by either parser's
output. Differential tests report disagreements, not "ours is right".

---

## 5. Sources (selection)

- vLLM source: `vllm/tool_parsers/hermes_tool_parser.py`, `vllm/tool_parsers/utils.py`,
  `vllm/entrypoints/openai/chat_completion/serving.py` (commit `e3844846`).
- vLLM issues: #69331 (open, pythonic truncation), #45256 (qwen3_coder closing brace),
  #53739 (open PR, parser-engine flush), #54003 (open, xgrammar compile timeout),
  #51660 (open, structured-output desync/OOM), #24584 (closed obsolete, disconnect),
  production-stack #59 (open, prefix-cache routing).
- SGLang source: `python/sglang/srt/function_call/base_format_detector.py`,
  `hermes_detector.py` (commit `bad4ba9eba`); `sgl-model-gateway/README.md`,
  `src/policies/cache_aware.rs`.
- SGLang issues: #50131, #52878, #46293, #35692, #45077 (open at research time);
  #6280 / PR #19524 and #35255 (cancellation fixes, merged).
- LiteLLM issues: #39431 (closed), #48834 (closed), #54358 (open PR); LiteLLM v1.109-1.110
  era.
- Envoy AI Gateway v1.0/v1.2 docs (K8s-native LLM routing, quotas, provider fallback).
- llm-d v1.0 docs (EPP, KV-cache-aware + load-aware scoring, flow control; K8s-first).
- Hugging Face transformers chat templating docs; vLLM PR #27622, issue #36907.
- XGrammar issue #54003; Outlines/SGLang grammar-cache issue #45077.

Issue statuses were fetched on 2026-11-28 and can change. Anything used in a public claim
must be re-checked against the exact release being compared.
