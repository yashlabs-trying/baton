# Packaging and reproduction

Deliverables (SHA-256 in `SHA256SUMS`):
- `baton-phase13.bundle`: git bundle of `feature/phase13-extreme-inference-optimization` including the baseline
  snapshot commit `5e36c6a`.
- `baton-phase13-patches.zip`: `git format-patch 5e36c6a..HEAD`.
- `baton-phase13-reports.zip`: this directory.

Import:
```
git clone baton-phase13.bundle baton-p13 && cd baton-p13 && git checkout feature/phase13-extreme-inference-optimization
# or, onto an existing checkout of the baseline snapshot:
git am --keep-cr patches/*.patch
```
Verify: `go mod verify && go test -race ./...`.

Reproduce:
- Stage/handler benchmarks: `go test ./internal/gateway -run XXX -bench 'BenchmarkP13(Stage|Handler)' -count=5`
- Ablation: build the same benchmark at each commit (script in reports/phase13/evidence/ablation_run.sh)
- End-to-end: `go run ./tools/phase13/loadharness -mode mock` plus `-mode drive` against gateway builds
- Schema: `P13_GEMINI_CORPUS=... P13_OUT=... go test ./internal/compat -run TestP13GeminiCorpus`, then
  `python3 tools/phase13/schema_oracle/oracle.py <oracle_input.jsonl> <out.jsonl>` (needs jsonschema and
  hypothesis-jsonschema)
- Reports: `python3 tools/phase13/build_reports.py`

Limitations:
- Single 2-vCPU machine with client, gateway and mock co-located.
- Loopback only; no real backend or network.
- LiteLLM run as one local worker.
- Report titles and question wording are reconstructed from the spec's themes (see 26 and 27).
