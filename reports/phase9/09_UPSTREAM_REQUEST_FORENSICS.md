# Upstream request forensics

Available evidence: Q2 transcripts (parsed messages/tool calls), LiteLLM 1.111.1 direct/proxy probes, exact request-equivalence capture, Phase 8 Responses payloads and qual4 outbound bodies. Q2 lacks raw upstream bytes.

Known: LiteLLM differs from direct only by omitting `content:null` in the captured request; prompt rendering null vs missing is byte-identical. Q2 argument escaping differs at model output. No raw Q2 request/response capture exists; causal proof requires GPU capture.
