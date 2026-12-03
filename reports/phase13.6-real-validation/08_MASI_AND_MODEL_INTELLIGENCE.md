# MASI and model intelligence

- Production MASI profile was enabled without a workaround; runtime declaration matched vLLM 0.10.2 + Hermes and the model profile ID. The template SHA-256 matched exactly.
- Historical result: Baton-MASI **15/16**; Direct **1/16**; LiteLLM **1/16**; Baton-off **1/16**. The integrated candidate therefore preserves the historical causal finding.
- MASI changed the effective model-facing request (one fewer prompt token in simple probes; root `additionalProperties:false` representation). The exact direct-transformed equivalent was not run.
- Fresh result: MASI **7/27**, Baton-off **8/27**, Direct **10/27**. No fresh intelligence gain; one MASI-specific regression (c02/c09/c10) and a tool-continuation regression appeared.
- Model failures dominate: 13/15 historical Direct failures were literal-escaping/import failures; fresh failures were mostly missing final artifacts, Python-style JSON, or wrong values. These are model limitations unless the gateway changed the effective request.
