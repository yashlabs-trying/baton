# 01: Phase 9 causal evidence reconciliation

**Verdict: the Phase 9 mechanism holds up against the raw captures, with one
correction. LiteLLM's transformation is broader than "remove
additionalProperties:false". On the Phase 9 schemas the extra parts happened
to do nothing.** The direct intervention arm (Condition B) was never run, so
the cause is strongly supported but not independently intervened on.

## Inputs (verified by hash)

`reports/phase9/evidence/gpu_causal/*.jsonl`. Hashes are in
`evidence/phase9_gpu_causal_sha256.txt`. The two first-turn fixtures used in
tests hash to the request SHA-256 values Phase 9 recorded (`2a74929e…`
direct, `bf289f77…` LiteLLM).

Runtime (from `environment.txt`): vLLM 0.10.2, torch 2.8.0+cu129,
transformers 4.56.2, RTX 4000 Ada 20 GB, `--enable-auto-tool-choice
--tool-call-parser hermes`, no guided-decoding flags. Requests: temperature
0, seed 123, max_tokens 1024, `tool_choice:"auto"`, non-streaming.
LiteLLM 1.111.1 via `hosted_vllm/` (`tools/gpu_p9/make_litellm_runner.py`).

**Not recorded by Phase 9:** the weights revision of `/root/qwen7b`, the
served tokenizer's chat-template digest, and the vLLM environment variables.
The runbook now records all three.

## Request differences (script: `evidence/scripts/diff_arms.py`, output in `evidence/phase9_reconciliation_output.txt`)

| Comparison (first turn, 16 tasks) | Result |
|---|---|
| direct vs Baton c30 vs Baton Phase 8 | identical JSON (16/16) |
| direct vs LiteLLM, raw | 48 differences, all `-additionalProperties` (16 × 3 tools) |
| direct vs LiteLLM, after removing root `additionalProperties:false` from direct | 0 semantic differences |
| Locations of `additionalProperties` | root of each `parameters` only; every schema is flat |
| `strict` keys anywhere, any arm | none |
| `tool_choice` | `"auto"` in all 195 captured requests |
| Other byte differences | top-level key order (`temperature` before `max_tokens`) and `", "` separators. vLLM parses the JSON and re-renders tools through the chat template, so neither reaches the model. |
| Prompt tokens, first turn | direct 323–328, LiteLLM 308–313: exactly 15 fewer, 5 per removed member |

## Output differences (script: `evidence/scripts/order_and_outputs.py`)

| | first turn: literal `\n` in argument | first turn: real newline | no multiline string |
|---|---:|---:|---:|
| direct | 15 | 0 | 1 |
| LiteLLM | 0 | 15 | 1 |

Across all turns: direct 23 responses with literal `\n` and 1 with a real
newline. LiteLLM 23 with real newlines and none literal. Phase 8 matched
direct exactly. These classes come from the `response_text` vLLM returned to
each client, so Phase 9 is right that this is generation, not gateway
post-processing.

## Why decoding constraints are excluded on this runtime (source review)

- vLLM v0.10.2 `ChatCompletionRequest._get_guided_json_from_tool`: returns a
  schema only for a named tool or `"required"`, and `None` for `"auto"`.
  `check_tool_usage` maps a missing `tool_choice` to `"auto"`.
- The Hermes parser's `adjust_request` returns the request unchanged.
- `serving_chat.py`: `tool_dicts = [tool.model_dump() for tool in request.tools]`
  goes to the chat template. Qwen2.5's template writes each tool as JSON
  inside `<tools>`, so the schema keyword is **text the model reads**.
- The server was launched with no guided-decoding options.

So on this runtime the effect has to come from the prompt representation.
This is established by reading the source and checking the launch flags, not
by running a factorial experiment.

## What LiteLLM 1.111.1 actually does (wheel sha256 `5ade9ddb…`)

`hosted_vllm/chat/transformation.py::map_openai_params`:

1. `remove_additional_properties`, recursive at all depths, removing only `False`.
2. `remove_strict_from_schema`, recursive, **deleting every key named
   `strict`**. That includes `function.strict` and also a tool *parameter*
   named `strict` (a silent contract mutation).
3. `_convert_custom_tools_to_function_tools`.

The generic block in `litellm/utils.py` never runs, because it checks
`isinstance(non_default_params, list)` on a dict. Steps 2 and 3 were no-ops on
the Phase 9 schemas, as the capture diff confirms.

## Confidence

| Claim | Confidence | Basis |
|---|---|---|
| Model-visible difference on turn 1 is only the 3 removed root members | CONFIRMED | byte/JSON diff, 16/16 |
| Effect is generation, not post-processing | CONFIRMED | raw vLLM responses |
| Effect is prompt representation, not constrained decoding (this runtime) | HIGH | vLLM 0.10.2 source + launch flags; no factorial run |
| Removing the key alone causes the effect | HIGH, not intervened | greedy decoding reproducible across 3 identical arms; only one model-visible difference; but no Condition B arm |
| Generalizes beyond the 16 selected tasks, other Qwen builds, other runtimes | UNKNOWN | not tested |

**Missing experiment:** Condition B (direct + only the key removed) and
Condition D (LiteLLM + key restored). Both are prepared in `tools/gpu_p10/`.
