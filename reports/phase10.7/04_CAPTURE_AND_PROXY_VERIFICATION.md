# Capture and proxy verification

The corrected proxy was re-exercised in the qualification worktree:

| Check | Result |
|---|---|
| capture-only exact bytes | PASS |
| drop only root eligible member | PASS |
| restore manifest object and key order | PASS (`additionalProperties`, `type`, `properties`) |
| 2.1 MB request retained in full | PASS |
| locked JSONL writes | present |
| live streaming latency measurement | NOT APPLICABLE (proxy buffers) |

No live upstream was used. The proxy is suitable only for the non-streaming primary causal arm, not for native streaming latency claims.
