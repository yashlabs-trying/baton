# 08 Model-intelligence research

Sources are listed in `evidence/research_source_manifest.json`. The 22 hypotheses, with every required field, are in `evidence/model_intelligence_hypotheses.json`.

## Source findings that changed decisions

- **Hermes parsing (vLLM):** the parser re-serializes the model's JSON arguments. A doubled escape the model emits therefore survives as a literal backslash in the decoded argument. No gateway validator can see this as a schema error, because the value is a valid string. Detecting it needs a semantic signature (report 11).
- **Determinism:** vLLM and SGLang both document that temperature 0 can change output with batch composition, and ship opt-in batch-invariant modes (`VLLM_BATCH_INVARIANT=1`, `--enable-deterministic-inference`). This removed the evidential basis of the 13.5 `deterministic_repeat` rule (report 16).
- **Constrained decoding:** vLLM's `tool_choice=required` uses guided decoding, and Dynamo's structural tags constrain the tool-call format. No 13.6 failure was a malformed call, so this hypothesis (H08) was not prioritised.
- **KV events:** vLLM publishes `BlockStored`, `BlockRemoved` and `AllBlocksCleared` over ZMQ, with a high-water mark past which events are dropped. A residency index must tolerate drops, and Baton would need a new ZMQ dependency (report 17).
- **Context management:** in the Lindenbauer et al. study (SWE-agent), observation masking roughly halved cost at an equal solve rate. On the 13.6 tasks it would remove only about 3% of prompt tokens (report 14).

## Not studied first-hand this phase

DeepSeek, Mistral, Llama, Gemini and Anthropic tool behaviours, and the internals of llguidance, Outlines, Guidance and BFCL. No live model was available to test them, and no 13.6 failure pointed at them. They remain in the register as untested; no claims are made about them.

## Strongest hypotheses (selected for implementation)

- H01: failure-conditioned recovery.
- H11: stale replay.
- H12: idle timeout.
- H13: size-aware admission.
- H09: regeneration correction.
- H18: patternProperties enforcement.

## Explicitly rejected

- **H20:** gateway repair of Python-dict file contents. It would rewrite file contents.
- **H14:** history-encoding defect. Refuted by the identical trajectories.
