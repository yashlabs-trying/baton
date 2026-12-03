# Phase 13.6 reproduction

## Candidate
- Worktree: `baton-qual8-real-agent-validation`
- Branch: `qualification/phase13.6-real-agent-validation`
- Base: Phase 13.5 integrated `4672f65`
- P0 correctness commit: `877907f` (`propertyNames`)
- Binary: `bin/baton_p13.6_linux_amd64`

## Inputs and integrity
- Phase 13.5 bundle, patches and reports were verified against the supplied SHA-256 sums before import.
- Supplied report files: 53/53 byte-identical.
- Full task manifest: `frozen_task_manifest.json` (100 definitions, SHA-256 in file).
- Execution block: 27 tasks; 15 enterprise definitions are blocked without Composio accounts.

## Runtime
- GPU: RTX A4000 16 GB, driver 595.112.07, CUDA 13.2.
- Backend: vLLM 0.10.2, Qwen2.5-7B-Instruct-AWQ, Hermes parser, 16,384 context, native prefix caching.
- Template SHA-256: `cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f`.
- LiteLLM: 1.111.1 (the requested 1.112.0 was not available).
- Generated code: WSL Bubblewrap, private network/PID/mount namespaces, cleared environment, resource limits.

## Commands
```bash
# Build
GOOS=linux GOARCH=amd64 go build -o bin/baton_p13.6_linux_amd64 ./cmd/gateway

# Local secure sandbox and gateway services
bash benchmarks/phase13_6/start_local.sh

# Fresh matched block
python3 benchmarks/phase13_6/runner.py --base-url http://127.0.0.1:18000/v1 --model qwen2.5-7b-instruct-awq --manifest reports/phase13.6-real-validation/frozen_task_manifest.json --out reports/phase13.6-real-validation/evidence/agent_direct.jsonl --condition direct
python3 benchmarks/phase13_6/runner.py --base-url http://127.0.0.1:18001/v1 --model qwen-local --manifest reports/phase13.6-real-validation/frozen_task_manifest.json --out reports/phase13.6-real-validation/evidence/agent_litellm.jsonl --condition litellm
python3 benchmarks/phase13_6/runner.py --base-url http://127.0.0.1:18002/v1 --model qwen2.5-7b-instruct-awq --manifest reports/phase13.6-real-validation/frozen_task_manifest.json --out reports/phase13.6-real-validation/evidence/agent_baton_masi.jsonl --condition baton_masi
python3 benchmarks/phase13_6/runner.py --base-url http://127.0.0.1:18003/v1 --model qwen2.5-7b-instruct-awq --manifest reports/phase13.6-real-validation/frozen_task_manifest.json --out reports/phase13.6-real-validation/evidence/agent_baton_off.jsonl --condition baton_off

# Historical causal partition
python3 benchmarks/claude_harness/qual2/agent_runner.py --base-url http://127.0.0.1:18000/v1 --model qwen2.5-7b-instruct-awq --token local --manifest reports/phase10.7/evidence/historical_16_manifest.json --out reports/phase13.6-real-validation/evidence/hist_direct.jsonl --condition direct
# repeat for 18001/litellm, 18002/baton_masi, 18003/baton_off

# Hosted and cache probes
bash benchmarks/phase13_6/run_hosted.sh
python3 benchmarks/phase13_6/cache_probe2.py

# Rebuild reports/evidence
python3 reports/phase13.6-real-validation/evidence/scripts/build_evidence.py
python3 reports/phase13.6-real-validation/evidence/scripts/build_reports.py
```

## Interpretive limits
- The 27-task fresh block is a development/calibration set, not a sealed holdout.
- No direct-transformed MASI control; MASI is isolated only by Baton-off.
- Full 188,321-instance schema oracle was not rerun because source schema corpus was not present.
- Live FIFO admission, multi-replica telemetry, G5 recovery, Composio execution and 500/1,000 concurrency were not completed.
- GPU termination is not confirmed. Check the provider dashboard.
