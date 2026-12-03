# Phase 13.7 reproduction

Environment: Go 1.24.7, Python 3.12. The venvs used here: LiteLLM 1.112.0 with uvicorn 0.55, httpx 0.29 and the openai SDK; and an oracle venv with jsonschema 4.26.0 and hypothesis-jsonschema 0.23.2. OpenSSH 9.6 and bubblewrap are also required. No GPU or paid API is used.

```bash
# Build, tests, race, vet, modules
go build ./... && go test ./... && CGO_ENABLED=1 go test -race ./... && go vet ./... && go mod verify

# 27-task forensics, waste ledger, context measurements (read the 13.6 evidence unchanged)
E=reports/phase13.6-real-validation
python3 -I tools/phase13_7/forensics/build.py $E/evidence $E/frozen_task_manifest.json reports/phase13.7/evidence
python3 -I tools/phase13_7/waste/ledger.py $E/evidence reports/phase13.7/evidence/phase13_6_task_forensics.jsonl reports/phase12-ultimate5h/evidence reports/phase13.7/evidence
python3 -I tools/phase13_7/context/analyze.py $E/evidence $E/frozen_task_manifest.json reports/phase13.7/evidence/context_optimization_results.jsonl

# MASI detector and recovery counterfactual
python3 -I tools/phase13_7/masi/detector_eval.py reports/phase12-ultimate5h/evidence $E/evidence /tmp/det.json
python3 -I tools/phase13_7/masi/scan_all.py reports
python3 -I tools/phase13_7/masi/recovery_counterfactual.py reports/phase12-ultimate5h/evidence gpu_D.jsonl gpu_E.jsonl p12_gpu

# Transport fixtures A-O (build in a baseline worktree too for before/after)
go run ./tools/phase13_7/transport/eofrepro -out /tmp/eof.jsonl
# Real-stack race: local sshd on 127.0.0.1:2222 with a throwaway key, then
#   tools/phase13_7/transport/stack.sh NAME UPPORT TUNPORT KEEPALIVE DELAY_MS
#   tools/phase13_7/transport/mkconf.sh OUT ADDR BASEURL ["connection_replay: {mode: off}"]
#   python -I tools/phase13_7/transport/agentclient.py --base-url ... --n 2000 --gap-min 0.12 --gap-max 0.32 --seed 1371 --stats-url http://127.0.0.1:UPPORT/__stats --out f.jsonl --arm NAME

# Schema oracle (absolute paths; output dir must exist)
zcat reports/phase13.5/evidence/contract_oracle_instances_ecma.jsonl.gz > /tmp/inst.jsonl; mkdir -p /tmp/o
P135_CONTRACT_CORPUS=$PWD/reports/phase12-ultimate5h/evidence/composio_schemas.jsonl P135_CONTRACT_INSTANCES=/tmp/inst.jsonl P13_OUT=/tmp/o go test ./internal/schema -run TestP135ContractOracle
python -I tools/phase13_7/schema/propnames_witnesses.py reports/phase12-ultimate5h/evidence/composio_schemas.jsonl reports/phase13.5/evidence/contract_oracle_instances_ecma.jsonl.gz /tmp/pn.jsonl
PN_SYNTHETIC=1 python -I tools/phase13_7/schema/propnames_witnesses.py ... /tmp/pns.jsonl   # corpus written to /tmp/pns.jsonl.corpus.jsonl

# Mixed-workload admission and performance: tools/phase13/loadharness (-mode mock|drive|mixed); mix as in report 20.

# Rebuild structured evidence
python3 -I tools/phase13_7/build_evidence.py $PWD

# Live (spends GPU time): LIVE_AUTHORIZED=1 GPU_SSH=... GPU_SSH_PORT=... GPU_SSH_KEY=... benchmarks/phase13_7/run_live.sh
```

Artifact hashes for the packages are in `SHA256SUMS` next to `PACKAGE_README.md`. The input snapshot was SHA-256 `fc81ca5d0b941cbb75fe7084e5134a02057888f805fe34fe9c6001feb19b4927`.
