# Competitive scorecard

Verdicts: GO, CONDITIONAL GO, FAIL, INCONCLUSIVE, NOT TESTED.

| # | Dimension | Verdict | Basis |
|---:|---|---|---|
| 1 | Native execution correctness | GO | exact 52/52 parity vs direct |
| 2 | Cross-protocol correctness | CONDITIONAL GO | 0 local failures, no live |
| 3 | Universal provider coverage | CONDITIONAL GO | 105 unique, 37 uncaptured |
| 4 | Live provider compatibility | NOT TESTED | 0 live |
| 5 | Gateway latency | GO | 0.8 ms vs 20 ms LiteLLM |
| 6 | Gateway CPU efficiency | GO | 0.5?0.75 vs 14.7?20 ms |
| 7 | Gateway memory efficiency | GO | 34?61 MB vs ~600 MB |
| 8 | Large-request efficiency | GO | 0.6 ms vs 60 ms full re-encode |
| 9 | Streaming efficiency | CONDITIONAL GO | local only |
| 10 | Agent task success | NOT TESTED Q3 | Q2 conditional |
| 11 | Agent execution speed | NOT TESTED Q3 | Q2 wall time only |
| 12 | Token efficiency | FAIL 10% target | Q2 calls target failed |
| 13 | Model-call efficiency | INCONCLUSIVE | definitions conflict; no Q3 |
| 14 | Inference cost efficiency | NOT TESTED | no live/GPU cost |
| 15 | Precision recovery | FAIL benefit, GO safety | 0 natural fixes |
| 16 | Context management | INCONCLUSIVE | Q1 not overflow; Q3 absent |
| 17 | Long-session scalability | NOT TESTED | no session load |
| 18 | Concurrency | GO local | 6?8k RPS mock, clean |
| 19 | Overload resilience | GO | typed 503, no queue |
| 20 | Retry behavior | CONDITIONAL GO | bounded locally; SDK amplification untested |
| 21 | Security | CONDITIONAL GO | strong local; no external audit |
| 22 | Observability | CONDITIONAL GO | metrics/paths; missing per-stage capture |
| 23 | Maintainability | CONDITIONAL GO | moderate; type duplication |
| 24 | Competitive readiness | GO local | clear local advantages |
| 25 | Championship readiness | FAIL | live/GPU/causality missing |

## Where LiteLLM remains superior

- More live provider integrations historically; broader catalog.
- Device-code and provider-specific auth flows.
- Its Q2 agent success advantage is observed but causally unresolved.

## Where Baton is demonstrably superior

- Gateway latency, CPU and RSS under matched local load.
- Selective same-protocol transformation and large-body cost.
- Explicit capability rejection and typed error preservation.
- No Python runtime dependency.
