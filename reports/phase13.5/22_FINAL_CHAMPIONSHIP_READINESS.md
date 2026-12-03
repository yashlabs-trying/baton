# Final championship readiness

Ready locally: build, race suite and oracles green; Phase 13 performance preserved; new mechanisms have switches
and bounded state; live experiments are specified with decision rules.

Prerequisites before the 12-hour championship:
1. Authorisation and budget for plan blocks L1-L4 (report 20), run first as a short qualification.
2. Two identical GPU replicas with pinned model weights, vLLM prefix caching and /metrics reachable from Baton.
3. Secure generated-code execution in the WSL Bubblewrap sandbox on the championship host.
4. A pinned LiteLLM version and configuration for the comparison arm.
5. Connected read-only Composio test accounts (Phase 12 had none).
6. Frozen task sets (historical, fresh, sealed holdout, escape and general controls) and frozen hypotheses.
7. Decisions: nullable dialect for the tool catalogs in use; whether closed_objects is enabled for Gemini; a
   memory-admission budget sized to the host.
