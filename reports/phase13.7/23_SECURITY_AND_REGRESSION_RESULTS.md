# 23 Security and regression results

All results are at the candidate code head; the commit is in `evidence/candidate_manifest.json`.

| Check | Result |
|---|---|
| `go test ./...` | pass (15 packages) |
| `go test -race ./...` | **pass, 0 data races** (15 packages). This was the 13.6 gap; gcc/cgo is available here. |
| `go vet ./...` | clean |
| `go mod verify` | all modules verified; `go.mod` and `go.sum` unchanged since baseline (no new dependency) |
| `gofmt` | all files touched by 13.7 are formatted (pre-existing compat files untouched) |

**Security review of the new code:**
- **Transport trace:** off by default. Records carry error classes, not error text, so no URL, request content or credentials.
- **`X-Baton-Dispatch`:** exposes only `not_dispatched`, `dispatched_unknown` or `response_started`.
- **Replay:** never applies after a response byte, never to a fresh connection, and never to a late close. Every attempt is counted; nothing is hidden.
- **MASI recovery:** changes only the model-facing tools block, under an existing allow-listed profile. Output is validated against the original contract, and nothing (content, paths, arguments) is ever rewritten.
- **Admission:** all queues stay bounded. The tenant cap can only reject sooner, never later.
- **Harness:** generated code still runs only in the Bubblewrap sandbox, with the environment cleared and limits applied. The live runner changes only `sys.path`.
- **Credentials:** none were stored; the local fixture sshd used throwaway keys in the workspace.
- **Spending:** none. No GPU, AICredits or Composio spend; `run_live.sh` refuses to run without `LIVE_AUTHORIZED=1`.

**Behaviour changes that operators should know:**
1. With `max_retries > 0`, requests whose dispatch status is unknown are no longer retried. Set `retry_unknown_dispatch: true` to restore the old behaviour.
2. `deterministic_repeat` suppression now requires `deterministic_runtime: true`.
3. patternProperties is now enforced, so a call that violates it is rejected where it used to be accepted.
4. `configs/baton.yaml` sets `idle_conn_timeout: 4s`.
