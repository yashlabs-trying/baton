# Security and correctness

Local correctness: authoritative schema tests, MASI replay 16/16, tenant salt tests, retry accounting and session scoping pass. The secure benchmark sandbox remains local and was not re-run on a GPU host in this phase.

Open security conditions: actual vLLM `cache_salt` enforcement and cross-tenant timing isolation are unverified; a silent backend restart can leave stale placement state; generated-code sandbox must be verified on the eventual host.
