# Experimental integrity

- Source frozen at `c30a255`; no production code modified.
- Credentials read from a temp env file outside the repo; no secret printed or committed.
- Shared budget controller: ?60 planned cap, ?10 reserve, ?70 authorized. Actual wallet delta ?5.52.
- AICredits rate limit 60/min caused an initial agent run to receive 429s. Preserved as contaminated; the reported agent result is the **clean throttled rerun** (`agent_task_results.jsonl`).
- LiteLLM 1.111.1, Baton Linux bundle, AICredits live upstream used in the same harness.
- Warm/cold traffic was not controlled; hosted latency varies.
- No task or verifier was changed after outcomes. Two Gemini file-copy tasks failed for all arms under a strict exact-bytes verifier; this is a model behavior result, not a harness difference.
