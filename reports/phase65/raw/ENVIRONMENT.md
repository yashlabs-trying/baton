# Phase 6.5 raw environment

- Repository: `C:\Users\yashs\baton-phase6-5`
- Branch: `feature/phase6.5-competitive-optimization`
- Base commit: `133bd40` (Phase 2-6)
- Research package: `C:\Users\yashs\baton-research-round2\baton_litellm_round2`
  (from `C:\Users\yashs\Downloads\baton_litellm_round2.zip`)
- GPU evidence read-only: `C:\Users\yashs\baton\reports\phase3` (not modified)

## Host

- Windows 11 + WSL2 Ubuntu, Intel i5-1155G7, 8 logical CPUs, no GPU used.
- Go 1.27.0 linux/amd64.
- Python 3.14.4 (WSL), Python 3.13.15 (Windows BatonBench).
- Gateway pinned to CPU0, mock and load generator to CPU1 for perf runs.

## LiteLLM

- Version: 1.111.1 (PyPI).
- Wheel: `litellm-1.111.1-cp310-abi3-manylinux_2_28_x86_64.whl`
- SHA-256: `5ade9ddb34133670e612e9fa35576b360d54ec33eabc5e13e19636ba487ea17e`
- Claimed upstream commit: `5da7b2353e560e137bfff716fa7247692fed7883`
- Commit equivalence: **UNVERIFIED**. GitHub is unreachable from this host; only the
  PyPI artifact hash is verified.
- Rust gateway: `venv-litellm/bin/litellm-gateway` from the same wheel.
- pip freeze: `pip_freeze_litellm.txt`.

## Harness

- Vendored under `benchmarks/claude_harness/`.
- `goref` is the 124-line Go byte-forwarding reference, **not Baton**.
- Baton binary built from this branch; config generator in
  `benchmarks/claude_harness/phase65/phase65_common.py`.
- Raw results: `reports/phase65/raw/{functional,bench,overload,retry,sessions}/`.
