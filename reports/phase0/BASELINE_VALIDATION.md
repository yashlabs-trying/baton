# Phase 0 — Baseline Validation

Date: 2026-11-28/29. Environment: Windows 11 laptop, Intel i5-1155G7 (4C/8T),
15.7 GB RAM, no CUDA device, WSL2 Ubuntu with 8 threads, Docker CLI present but no GPU
passthrough. Qwen2.5-0.5B-Instruct Q4_K_M GGUF available locally.

## 1. Pinned baselines

| Component | Pin | How verified |
|---|---|---|
| vLLM source | commit `e3844846` (2026-09-29) | Local checkout; parser and chat-serving files read |
| vLLM Hermes parser | `vllm/tool_parsers/hermes_tool_parser.py` | Executed in the differential harness with framework stubs |
| SGLang source | commit `bad4ba9eba` (2026-09-27) | Local checkout; function-call detector and model gateway read |
| SGLang Model Gateway | vendored `sgl-model-gateway` | README + `src/policies/cache_aware.rs` inspected |
| Qwen2.5-0.5B-Instruct tokenizer/template | files fetched 2026-11-28 | SHA-256 in `profiles/models/.../MANIFEST.json`; template digest verified at load |
| llama.cpp Python server | 0.3.38 | Live CPU run |

The initial research machine had no GPU. Later on 2026-11-29 a user-supplied RunPod
(RTX 2000 Ada) was used for live vLLM 0.34.0 runs with Qwen2.5-7B-Instruct-AWQ. No paid
resources were initiated by this work. Results from that run are in
`reports/phase1/GPU_RESULTS.md`.

## 2. Method

### 2.1 Independent labels

`tools/genfixtures/gen_parser_fixtures.py` constructs tool calls from known tool names
and argument objects, serializes them in four formatting styles and five text contexts,
and labels validity by construction. Valid expected arguments are Python objects, not
gateway output. Invalid cases include truncations, duplicate keys, malformed numbers,
trailing commas, missing envelope fields, and nested markers.

Result: 1,227 fixtures (766 valid, 461 invalid).

### 2.2 Differential replay

`benchmarks/differential/run_differential.py` loads the real upstream Hermes parser
module from the pinned vLLM tree with minimal stubs for framework types (no torch), then
feeds identical raw bytes to upstream and Baton. Upstream completeness is judged by
independently parsing its emitted argument text with Python `json`.

Caveat: this isolates **parsing**, not generation. It cannot show whether vLLM's
generation-time constrained decoding would have prevented a failure.

### 2.3 Live baseline

llama.cpp + Qwen2.5-0.5B on CPU was run through the gateway's raw path. This is a
capability-limited protocol exercise, not an inference benchmark.

## 3. Upstream parser behavior on identical bytes

| Condition | Correct | False-valid calls | Missed valid | Total |
|---|---:|---:|---:|---:|
| Upstream vLLM Hermes, whole input | 1,088 | **97** | 42 | 1,227 |
| Upstream vLLM Hermes, byte-by-byte | 1,113 | **72** | 42 | 1,227 |
| Baton parser, whole input | 1,227 | 0 | 0 | 1,227 |
| Baton parser, byte-by-byte | 1,227 | 0 | 0 | 1,227 |

Representative upstream failures observed:

1. **Duplicate JSON keys accepted (last-wins).**
   `{"name":"edit","name":"other","arguments":{...}}` → upstream emits `edit`-family
   arguments with no error; Baton rejects `duplicate_key`.
2. **Duplicate argument keys accepted.** `{"x":1,"x":2}` → upstream emits `{"x":2}`;
   Baton rejects.
3. **Non-standard numbers accepted.** `{"n":NaN}` → Python accepts NaN; Baton rejects
   per JSON/RFC 8259.
4. **Nested `<tool_call>` tags extracted as a call.** Raw
   `<tool_call><tool_call>{...}</tool_call></tool_call>` yields a call upstream; Baton
   reports a malformed envelope.
5. **Closing tag inside a string truncates arguments.** For
   `{"content":"<tool_call>{fake}</tool_call>"}`, upstream's regex sees the inner
   `<tool_call>` and streams truncated args (`{"content":"<tool_call>{fake`); 40
   fixtures fail this way. Baton's scanner ignores markers inside strings.
6. **Incomplete closing tags.** One multi-call and one no-closing-tag case fail
   upstream while Baton accepts structurally complete JSON without a closing tag.

These are specific, reproducible behaviors of the pinned commit. They are not claims
that vLLM fails all streaming; delta-size and parser-specific bugs remain separately
documented in `docs/research/COMPETITIVE_TECHNICAL_ANALYSIS.md`.

## 4. Native and constrained baselines

Conditions A and B were executed live on a user-supplied GPU host:

- Engine: vLLM 0.34.0 (installed wheel; the source-analysis pin remains `e3844846`).
- Model: Qwen2.5-7B-Instruct-AWQ, 16 GB RTX 2000 Ada, 8192 context.
- A (native Hermes auto): 40/50 tasks passed, twice.
- B (`tool_choice=required` on the first turn): 39/50 tasks passed.

Direct SGLang and SGLang Model Gateway comparisons were not run and remain
unmeasured. See `reports/phase1/GPU_RESULTS.md` for the full condition table,
transcripts, and caveats.

## 5. Baseline conclusion

At the protocol layer, a reproducible baseline exists: on independently labeled raw
outputs, the pinned upstream Hermes parser produces 97 false-valid calls (7.9% of the
corpus) and misses 42 valid ones, while Baton produces 0 false-valid and 0 missed.

Generation-level baselines were later established on GPU: direct native vLLM 7B passed
40/50, Baton native 40/50, and Baton raw 47/50 (repeatable). The raw-path delta is not
fully attributed; see the final verdict. No SGLang baseline exists.
