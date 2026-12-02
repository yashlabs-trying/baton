# Optimization opportunity map

Ranked by evidence-backed impact and validation cost. No speculative feature is
recommended without a measurable mechanism.

| # | Area | Opportunity | Observed? | Baton-controllable? | Priority | Upper bound |
|---:|---|---|---|---|---|---|
| 1 | Causal | Byte-capture Q2 escaping with GPU replay | yes, 24 tasks | partly | P0 | resolve 23-task gap |
| 2 | Agent | Test encoded history as profile arm | Q2 +17.5 pp/80 | yes | P0 | up to +17.5 pp on subset |
| 3 | Reliability | Fix undeclared-tool / incomplete raw | 4/160 | yes | P0 | 4 tasks = 2.5 pp |
| 4 | Live | Verify representative providers | 0 live | yes | P0 | correctness unknown |
| 5 | Efficiency | Avoid full re-encode when path ineligible | 60 ms/4 MiB | yes | P1 | ~60 ms per affected 4 MiB |
| 6 | Precision | Decide repair keep/remove | 0 natural benefit | yes | P1 | remove maintenance cost |
| 7 | Context | Real 25/50/75/90% ladder | not tested | partly | P1 | unknown |
| 8 | Sessions | SQLite load at c=64?1000 | 0.2 ms/turn | yes | P1 | unknown |
| 9 | Build | Reproducible Linux build | substitution | yes | P1 | release integrity |
| 10 | Observability | Per-stage divergence IDs + hashes | Q2 missing | yes | P1 | faster diagnosis |
| 11 | Tokens | Tool-schema caching per session | 0.2 ms/32 tools | yes | P1 | gateway CPU only |
| 12 | Tokens | Avoid prompt-hash re-marshal | per turn | yes | P2 | small CPU |
| 13 | Types | Unify OpenAI chunk structs | source review | yes | P2 | maintainability |
| 14 | Coverage | Capture 37 providers | registry | yes | P1 | local verification |
| 15 | Compatibility | Anthropic structured via forced tool | unsupported | yes | P2 | capability |
| 16 | Compatibility | Bedrock structured mapping | unsupported | yes | P2 | capability |
| 17 | Auth | Device-code OAuth / IAM exchange | absent | yes | P2 | provider access |
| 18 | Context | Prefix-cache/session affinity | single replica | partly | P2 | unmeasured |
| 19 | Context | Duplicate observation/externalization | not implemented | yes | P2 | input tokens |
| 20 | Retry | SDK + gateway amplification matrix | untested | yes | P1 | call explosion |
| 21 | Performance | Quiet-host repetition of Stage C | WSL noise | yes | P1 | reliable claims |
| 22 | Security | External review | none | partly | P2 | trust |
| 23 | Metadata | Resolve absent-vs-false capability ambiguity | 2,060 models | yes | P2 | correctness |
| 24 | Live | Broader cheap-model coverage | 0 live | yes | P2 | evidence breadth |
| 25 | Complexity | Remove unused code/options | review | yes | P2 | maintainability |

Machine-readable: `evidence/optimization_opportunities.json` contains the
shorter evidence-linked list; this table expands it without inventing measured
benefits.
