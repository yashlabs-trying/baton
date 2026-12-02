# Experimental fairness

All arms use the same `agent_runner.py`, `verifier.py`, sandbox implementation, resource limits, workspace initialization and task manifests. No arm-specific sandbox policy exists. The sandbox is applied to generated-code verification, not selectively to Baton or LiteLLM.

Task manifests are hash-pinned; no task content or expected outcome was changed. Any sandbox-induced failure is classified by `sandbox_status` rather than silently counted as an intelligence failure.
