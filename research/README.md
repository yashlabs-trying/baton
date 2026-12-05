# research/

Material from Baton's development that is not part of the product but backs
published reports: lab configurations, phase-specific scripts, analysis notes
and benchmark harnesses. Nothing here is shipped, and nothing here is needed to
build, test or run Baton. Moved from `configs/`, `scripts/`, `benchmarks/` and
`docs/research/` before the first public release; see the path table in
[`reports/README.md`](../reports/README.md).

| Path | Contents |
|---|---|
| `lab-configs/` | gateway and LiteLLM configs used in lab and pod runs (the shipped configs are in `configs/` and `examples/`) |
| `scripts/` | phase-specific benchmark and verification scripts |
| `benchmarks/` | agent-evaluation harnesses, analysis scripts and phase benchmark setups (`phase13_6`, `phase13_7`) |
| `notes/` | competitive technical analysis, differentiation matrix, failure taxonomy, phase reproduction notes |

Some scripts here reference absolute paths and tools on the machines they were
written for; they document how a run was done rather than being portable tools.
