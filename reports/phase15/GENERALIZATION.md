# Phase 1.5 — Generalization

## 1. Model families tested

| Model | Size | Path | Status |
|---|---|---|---|
| Qwen2.5-0.5B-Instruct | 0.5B Q4 CPU | raw (llama.cpp), native (vLLM CPU? no) | Protocol/task CPU only |
| Qwen2.5-7B-Instruct-AWQ | 7B 4-bit | native + raw (vLLM GPU) | Live, 50 tasks |
| Qwen2.5-Coder-7B-Instruct-AWQ | 7B 4-bit | native smoke | Served; its chat template/tool behavior did not produce Hermes calls in auto mode, so no task suite |
| Second model family | — | — | **BLOCKED** |

All task evidence is Qwen2.5 family and shares the same 2,507-byte template digest. That
is **one family**, not cross-model generalization.

## 2. What a second-family test requires

- A 7–8B AWQ/GPTQ checkpoint with a vLLM-supported tool parser (e.g., Llama-3.1-8B,
  Mistral-7B, GLM-4-9B).
- A model profile containing only the fields the native path needs; do not claim raw
  rendering without a template-equivalence test.
- 50 tasks with independent verifiers and the same budget/turn policy.
- Acceptance: compare A, F and (if the native parser fails on malformed output) E;
  report failure classes, not only success rates.

## 3. Tool-syntax coverage

The parser is Hermes-specific. The fixture corpus covers Hermes and JSON/UTF-8 edge
cases. No claim is made for Pythonic, XML, DeepSeek, GLM, Kimi, Llama-JSON, or Mistral
tool syntaxes. Native vLLM can parse those, but Baton's raw path cannot.

## 4. Verdict

**BLOCKED.** Cross-model generalization has not been tested. The model-profile registry
supports adding a native-only family without architectural change, but that is a design
affordance, not evidence.
