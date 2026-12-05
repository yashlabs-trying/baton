# tools/

Test, verification and evaluation harnesses. None of this is shipped in the
release archives or the container image. Some packages are imported by tests
(`tools/apex/faultkit`), and several reports in `reports/` refer to these paths,
so they stay where they are.

## Used by CI and the release gate

| Path | What it does |
|---|---|
| `apex/faultmatrix` | pre-registered network fault matrix against a real `baton` binary (27 cases) |
| `apex/faultkit` | fault-injection helpers used by `internal/gateway` tests |
| `apex/qualsmoke` | qualification smoke: every Baton configuration against a mock (also serves the mock for the container smoke) |
| `apex/loadgen` | load generator that validates every response; used by the performance gate and soaks |
| `apex/perfgate.py`, `perf_thresholds.json` | pre-registered performance thresholds and the checker |
| `apex/seldiff` | Go tool selector vs the frozen Python reference |
| `genfixtures`, `reference` | parser fixtures and template-equivalence references (`make fixtures`) |
| `release/` | release-candidate replays: invalid-output events, escape corpora, tool-selection variants, SSH-tunnel keep-alive reproduction |

## Qualification and research harnesses

| Path | What it does |
|---|---|
| `ascension/harness` | agent task runner, verifier and bubblewrap sandbox used in the live qualification |
| `ascension/catalogbench`, `escapecorpus`, `escapereplay`, `perfbench.py`, `perfmock`, `repro502` | tool-selection, escape-repair, performance and 502-reproduction tools from Operation Ascension |
| `intelligence_lab` | offline experiments on tool-call failure modes |
| `gpu_p9`, `gpu_p10`, `live_round*`, `phase*`, `qual3`, and the scripts at this level | harnesses from earlier development phases, kept so their reports stay reproducible |

Scripts that run model-written code do so only inside the sandbox in
`ascension/harness/sandbox.py`, which fails closed when it cannot isolate.
