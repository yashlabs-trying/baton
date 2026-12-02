# End-to-end harness verification

Deterministic mock inference replay: one task generated `a.py`, the verifier executed it inside bwrap, and the harness recorded `success=true`, `reason="functions matched"`, `sandbox_status="ok"`, 2 turns, 1 tool call (`evidence/harness_replay_results.jsonl`).

This proves the secured path works end to end with a trusted verifier. It does not prove a real model outcome, MASI benefit or GPU compatibility. Historical model-response replay remains a GPU-host preflight item.
