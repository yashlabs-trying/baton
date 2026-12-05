# Reproducing the results

Everything needed to rerun Baton's published measurements is in this
repository: harnesses, configs, seeds, and the raw data the published numbers
were computed from. Running your own model and hardware through the same
harnesses is the best way to find out what Baton does for you.

## 1. Gateway-only and release regression (no GPU)

Requirements: Linux (or WSL2), Go 1.24+, Python 3, Docker (for the container
step), about 2.5 hours for the full run with soaks.

```bash
make build
make verify                                  # build, vet, tests, race detector
BASE_REF=4433b7e QUICK=1 OUT=/tmp/gate bash scripts/release_gate.sh   # short run (INCOMPLETE by design)
BASE_REF=4433b7e SOAK=1  OUT=/tmp/gate bash scripts/release_gate.sh   # full gate
cat /tmp/gate/summary.txt
```

The gate builds the baseline and `HEAD` binaries identically, then runs the
selector differential, fuzzing, qualification smoke, network fault matrix,
gateway-only benchmarks with the pre-registered thresholds in
`tools/apex/perf_thresholds.json`, the container smoke, the reproducible
release build and (with `SOAK=1`) the soaks. Every inference call goes to a
local mock; no paid service is contacted.

## 2. Live GPU qualification

The qualification run's exact environment, model hashes, gateway configs,
commands and seeds are recorded in
[`reports/final-qualification/REPRODUCIBILITY.md`](../../reports/final-qualification/REPRODUCIBILITY.md);
the scripts are in `reports/final-qualification/raw/scripts/`:

| Script | Phase |
|---|---|
| `mkconf.py`, `mkconf2.py`, `start_gw.sh`, `start_gw2.sh` | gateway configs and startup |
| `qualdrive.py`, `reverify.py`, `phaseb.py` | agent tasks (B), sandboxed verification |
| `streambench.py` | live latency and throughput (D) |
| `livecat.py` | live tool selection (E) |
| `cache.py` | prefix cache and isolation (F) |
| `gtest.py` | failure injection (G) |
| `stress.py` | 10-minute stress (H) |
| `leakscan.sh` | credential leak scan |

You need a GPU host with vLLM, the gateways to compare, and — for agent-task
verification — a host where bubblewrap can create user namespaces.

## 3. Charts

```bash
python3 benchmarks/charts/make_charts.py     # rewrites assets/benchmarks/*.svg from reports/ raw data
```

## 4. BatonBench

`benchmarks/batonbench` is a standard-library-only comparative harness
(profiles `local`, `qualification`, `championship`):

```bash
python3 -m benchmarks.batonbench --profile local --conditions direct,baton
```

See [benchmarks/batonbench/README.md](../../benchmarks/batonbench/README.md).

## 5. Reproducible release archives

```bash
make release                                 # dist/ with archives, SHA256SUMS, BUILD_MANIFEST.txt
```

The script derives `SOURCE_DATE_EPOCH` from the commit, sorts and normalizes
archive entries, and refuses a dirty tree. Two builds of the same commit with
the same Go toolchain produce identical `SHA256SUMS`.

## Sharing results

Use the *Benchmark report* issue template. Include hardware, model and
revision, inference server and version, Baton version and config, concurrency,
sample sizes, and raw output. Results where Baton does worse are as welcome
as results where it does better.
