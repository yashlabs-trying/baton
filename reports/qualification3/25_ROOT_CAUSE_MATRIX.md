# Root cause matrix

| ID | Weakness | Frequency | Path/provider | First divergence | Root cause | Confidence | Evidence | Impact |
|---|---|---|---|---|---|---|---|---|
| RC-01 | Q2 LiteLLM native advantage | 30 tasks | native | model generation / parsing | owning q2 report attributed to escaping; Q3 probes refute client normalization; prompt null/missing identical | UNRESOLVED | transcripts 0/24 vs 23/24; 1.111.1 probes | up to 23 tasks |
| RC-02 | Raw undeclared-tool rejection | 2/160 Q2 | raw | tool validation | model called undeclared tool; correct protective rejection | STRONG | q2_fix_052/060 | task failure |
| RC-03 | Incomplete raw envelope | 2/160 Q2 | raw | parser | truncated/incomplete envelope | STRONG | q2_fix_063/context_154 | task failure |
| RC-04 | Repair inert | 0 fixes/0 regressions | raw | validation | no naturally recoverable defect | CONFIRMED | repair arm identical | maintenance cost |
| RC-05 | Large-body re-encode | when fast path ineligible | all | request transform | full decode/re-encode | CONFIRMED | 60 ms vs 0.6 ms | ~60 ms/4 MiB |
| RC-06 | LiteLLM proxy cost | every request | gateway | gateway | Python proxy | CONFIRMED | 20 ms/600 MB | competitor loss |
| RC-07 | Anthropic structured unsupported | every request | Anthropic | transform | no response_format | CONFIRMED | 2 unsupported cases | capability gap |
| RC-08 | Bedrock structured unsupported | every request | Bedrock | transform | no response_format | CONFIRMED | 2 unsupported cases | capability gap |
| RC-09 | 37 uncaptured providers | registry | provider | live | no LiteLLM capture/live run | CONFIRMED | registry states | unverified breadth |
| RC-10 | No Q3 live/GPU evidence | campaign | all | experiment | not authorized | CONFIRMED | 0 live, 0 GPU | block |
| RC-11 | Context pressure untested | campaign | all | experiment | Q1/Q2 prompts far below limit | CONFIRMED | ~323 tokens | unknown |
| RC-12 | Session scalability untested | campaign | sessions | experiment | not load-tested | CONFIRMED | no c=64 session run | unknown |

Source references for gateway/transform: `internal/gateway/*`, `internal/compat/*`,
`internal/backend/*`, `internal/reliability/*`. Machine-readable:
`evidence/root_causes.json`.
