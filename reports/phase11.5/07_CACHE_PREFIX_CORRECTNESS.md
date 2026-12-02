# Cache prefix correctness

Independent defect found: `observeExecution` used the previous observed prompt count and `LastReplica` for a warm cost even when tools or the leading system/developer prefix changed. A session with a new system prompt could therefore be treated as cache-warm.

Fixed by requiring `LastPrefix == Shape.PrefixHash`, `LastPrefixTool == Shape.ToolsHash`, and non-decreasing input bytes before using `Preferred`/`WarmCost`. The prefix hash now includes the first non-system message so a changed task is not confused with append-only turns. `TestChangedPrefixDoesNotClaimStickyWarmPlacement` passes.

Residual: later-history replacement/branching cannot be fully proven from byte length; it is conservatively not warm when input shrinks, but same-length replacement remains an estimate.
