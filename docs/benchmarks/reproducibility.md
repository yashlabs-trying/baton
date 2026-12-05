# Reproduction Guide

All commands assume the repository root. On this Windows host the Go toolchain must
run inside WSL because Windows Application Control blocks locally built test binaries.
`scripts/wsl.sh` sets PATH/GOCACHE and cds into the repo.

## 1. Build and test

```bash
wsl.exe bash scripts/wsl.sh go build ./...
wsl.exe bash scripts/wsl.sh go test ./...
wsl.exe bash scripts/wsl.sh go test -race ./internal/gateway ./internal/parser \
  ./internal/reliability ./internal/schema ./internal/backend
wsl.exe bash scripts/wsl.sh go vet ./...
```

On a normal Linux/macOS host:

```bash
go build ./...
go test ./...
```

## 2. Regenerate fixtures

```bash
python3 tools/genfixtures/gen_parser_fixtures.py
# Requires transformers + tokenizers (Python 3.12), no torch needed:
python3 tools/reference/template_equiv.py
```

Template equivalence is asserted by `internal/model/template_test.go`. It compares
against `transformers.apply_chat_template` output stored in
`tests/fixtures/template/cases.json`.

## 3. Differential baseline vs upstream vLLM Hermes parser

```bash
go build -o /tmp/batonctl ./cmd/gatewayctl
python3 benchmarks/differential/run_differential.py \
  --vllm /path/to/vllm-checkout \
  --fixtures tests/fixtures/parser/generated.jsonl \
  --batonctl /tmp/batonctl \
  --out reports/phase0
```

The harness loads the real upstream parser module with minimal stubs for framework
types (no torch/GPU) and feeds identical bytes to both parsers.

## 4. Hot-path and TTFT benchmarks

```bash
BATON_BENCH=1 go test ./internal/gateway \
  -run 'TestHotPathLatency|TestBufferingTTFT' -v
```

Outputs: `reports/phase1/HOTPATH_RAW.json`, `reports/phase1/BUFFERING_TTFT_RAW.json`.

## 5. Parser benchmark

```bash
go test ./internal/parser -run '^$' -bench . -benchmem
```

## 6. Fuzzing

```bash
go test ./internal/parser -run '^$' -fuzz FuzzHermesParser -fuzztime 60s
```

## 7. Live CPU evaluation (llama.cpp)

Prerequisites: a GGUF model, `llama-cpp-python` server, and the gateway binary.

```bash
# Terminal 1
python -m llama_cpp.server --model /path/qwen2.5-0.5b-instruct-q4_k_m.gguf \
  --host 127.0.0.1 --port 8001 --n_ctx 4096 --n_threads 4

# Terminal 2
export BATON_TOKEN=testtoken
go run ./cmd/gateway -config configs/llamacpp.yaml -addr 127.0.0.1:8090

# Terminal 3
BATON_URL=http://127.0.0.1:8090 BATON_TOKEN=testtoken \
  python3 benchmarks/agent/cpu_agent_eval.py
```

Or run the scripted version (starts/stops both servers):

```bash
bash benchmarks/agent/run_live_eval.sh
```

## 8. vLLM GPU evaluation (verified on a supplied GPU host)

Verified configuration: vLLM 0.34.0 + Qwen2.5-7B-Instruct-AWQ on a 16 GB card.

```bash
vllm serve Qwen/Qwen2.5-7B-Instruct-AWQ \
  --served-model-name qwen2.5-7b-instruct-awq \
  --enable-auto-tool-choice --tool-call-parser hermes \
  --max-model-len 8192 --gpu-memory-utilization 0.9

go run ./cmd/gateway -config configs/pod7bg.yaml       # native, :8080
go run ./cmd/gateway -config configs/pod7bg_raw.yaml   # raw, :8091
```

50-task conditions (same tasks and verifiers):

```bash
python3 benchmarks/agent/gpu_agent_eval.py --base-url http://127.0.0.1:8000/v1 \
  --model qwen2.5-7b-instruct-awq --condition A --out reports/phase1/GPU_A_7b.json

python3 benchmarks/agent/gpu_agent_eval.py --base-url http://127.0.0.1:8000/v1 \
  --model qwen2.5-7b-instruct-awq --condition B --tool-choice required \
  --out reports/phase1/GPU_B_7b.json

python3 benchmarks/agent/gpu_agent_eval.py --base-url http://127.0.0.1:8080/v1 \
  --token gputest --model qwen2.5-7b-instruct-awq --condition F \
  --out reports/phase1/GPU_F_7b.json

python3 benchmarks/agent/gpu_agent_eval.py --base-url http://127.0.0.1:8091/v1 \
  --token gputest --model qwen2.5-7b-instruct-awq --condition E \
  --out reports/phase1/GPU_E_7b_raw.json
```

Hot-path:

```bash
DIRECT=http://127.0.0.1:8000/v1 GATEWAY=http://127.0.0.1:8080/v1 \
MODEL=qwen2.5-7b-instruct-awq python3 benchmarks/agent/gpu_hotpath.py
```

Live vLLM 0.34.0 differs from the source-analysis commit `e3844846`; record the engine
version with any comparison.

## 9. Docker

```bash
docker build -t baton-gateway:dev .
BATON_TOKEN=testtoken docker compose -f deploy/docker-compose.yaml up
```

The GPU compose profile requires CUDA access and an authorized model/GPU allocation.

## 10. Phase 1.5 audit and replay

```bash
# benchmarks, profiles, load
go test ./internal/gateway -run '^$' -bench 'BenchmarkGateway' -benchmem \
  -cpuprofile reports/phase15/gateway_cpu.prof -memprofile reports/phase15/gateway_mem.prof
BATON_LOAD=1 go test ./internal/gateway -run TestMockConcurrencyLoad -v

# offline causal replay of captured native outputs (WSL/host with vLLM checkout)
go build -o /tmp/batonctl ./cmd/gatewayctl
python3 benchmarks/differential/causal_replay.py
```

Paired task outcomes are derived from the Phase 1 condition JSONs; the committed
`reports/phase15/task_pairs.json` and `TASK_LEVEL_ANALYSIS.md` are the source of record.

## 11. Phase 4 performance and Phase 5 soak (local mock)

```bash
# Hot path with in-process mock (writes reports/phase4/HOTPATH.json)
BATON_BENCH=1 go test ./internal/gateway -run TestHotPathPhase4 -count=1

# Concurrency sweep (writes reports/phase4/CONCURRENCY_SWEEP.json)
BATON_LOAD=1 BATON_LOAD_FULL=1 go test ./internal/gateway -run TestConcurrencySweep -count=1

# Shortened soak (writes reports/phase5/SOAK.json)
BATON_SOAK=1 BATON_SOAK_SECONDS=20 go test ./internal/gateway -run TestSoakStability -count=1
```

On Windows, if Application Control blocks the test executable, build it once and run it
from the package directory:

```powershell
go test -c -o bin\gwtest.exe ./internal/gateway
Push-Location internal\gateway
$env:BATON_LOAD='1'; $env:BATON_LOAD_FULL='1'
..\..\bin\gwtest.exe -test.run TestConcurrencySweep -test.timeout 900s
Pop-Location
```

## 12. BatonBench local qualification

```bash
go build -o bin/baton ./cmd/gateway
python -m benchmarks.batonbench.selftest
python -m benchmarks.batonbench --profile local --conditions direct,baton,baton_recovery
```

Outputs land in `reports/batonbench/local/`. LiteLLM is only tested when a live proxy is
provided:

```bash
python -m benchmarks.batonbench --profile local \
  --conditions direct,litellm,baton,baton_recovery --litellm-url http://127.0.0.1:4000
```

## 13. Static release binaries

```bash
bash scripts/build_release.sh
# Linux amd64/arm64 + stripped gatewayctl binaries in dist/
```

## 14. Qualification and championship

Qualification requires a shared real backend and all competitors; it is not run by the
local profile. Frozen gates and time budgets are in
`benchmarks/batonbench/profiles.py`, and the runbook is
`reports/QUALIFICATION_BENCHMARK_PLAN.md`.

```bash
# Only on a scheduled qualification host with a live backend:
python -m benchmarks.batonbench --profile qualification --allow-qualification \
  --conditions direct,litellm,baton,baton_recovery --litellm-url "$LITELLM_BASE_URL"

# Championship is intentionally not executed here:
python -m benchmarks.batonbench --profile championship --allow-championship
```
