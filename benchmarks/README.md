# benchmarks/

Benchmark tooling. Results and how to read them: [`docs/benchmarks/`](../docs/benchmarks/README.md).

| Path | What it does |
|---|---|
| `batonbench/` | standard-library Python harness comparing Direct, Baton and other gateways on agent-style tasks (`python3 -m benchmarks.batonbench --help`) |
| `mockvllm/` | Go mock of vLLM's OpenAI surface for gateway-only measurements |
| `differential/` | parser differential against reference implementations (`make differential`) |
| `providerbench/` | contract and performance checks for the hosted-provider engine (mocks by default) |
| `charts/make_charts.py` | regenerates `assets/benchmarks/*.svg` from the raw data in `reports/` |

Phase-specific harnesses were moved to [`research/benchmarks/`](../research/benchmarks/).
