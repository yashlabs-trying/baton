# Combined-mechanism interactions

| Interaction | Test / evidence | Result |
|---|---|---|
| MASI + replica pool | `TestPoolKeepsMASIActive` | applied; transformed body reaches the selected replica |
| MASI + tenant salt | `TestTenantCacheIsolationEndToEnd` | wire bytes = MASI output + salt as last member; salt stable per tenant, distinct across tenants |
| Pool + single retry layer | `TestPoolFailoverUsesTheSingleRetryBudget` | failover within one budget; next turn sticks to the replica that served |
| Pool + cancellation | load accounting returns to zero after cancellations and errors | ok |
| Affinity + overload | simulator S2–S4 | cost model leaves warm overloaded replicas; pure affinity does not |
| Context signals + placement | shared single `ShapeOf` pass and session entry | one hook, one table |
| Re-encode path + salt | `TestCacheSaltOnRawAndRebuiltBodies` | salted on both paths |
| Regeneration + MASI | not tested with a model | regeneration patches `tool_choice: required` into the transformed body — unverified combination; keep regeneration off with MASI |
| Context reduction + prefix reuse | not implemented | n/a |
| Retry suppression vs legitimate recovery | `TestGatewayRetryStillUsedWithoutTransportBudget` | one layer still retries |

Combined local ablation (`ablation_results.json → mechanism_ablation_local`): each mechanism's overhead is individually small and they share the same hook; no negative interaction was observed in local tests. Positive net value on real inference is unproven.
