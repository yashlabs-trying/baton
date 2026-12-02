# Twelve-hour championship plan

Prerequisites: two equivalent GPU replicas with pinned Qwen weights and vLLM prefix caching; verified bwrap host compatibility (or local sandbox with remote inference); pinned LiteLLM; connected read-only Composio test accounts; AICredits budget explicitly capped; frozen task partitions and hypotheses.

Plan: 2h runtime/preflight and MASI/fresh tasks; 3h cache/routing with two replicas; 2h hosted cross-model/protocol/schema matrix; 2h Composio workflows; 1.5h gateway concurrency/soak; 1.5h analysis/evidence/report. Do not execute without new authorization.
