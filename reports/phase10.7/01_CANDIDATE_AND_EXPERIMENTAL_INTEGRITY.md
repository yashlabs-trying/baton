# Candidate and experimental integrity

Frozen tag: `ff891ed` (`phase10.6-candidate-frozen`). Production code: `31b8a5e`. Source diff between them is empty for `internal/`, `cmd/`, `profiles/`, `configs/`, `go.mod`, `go.sum`; the tag differs only through reports, evidence, scripts and test aliases.

Binary: `bin/baton_p10.7_linux_amd64`, SHA-256 in `candidate_manifest.json`. Capture proxy: `tools/phase10_5/safe_capture_proxy.py`. Task manifest and verifier hashes: `task_manifest_hashes.json`, `task_partition_validation.json`.

The historical 16-task manifest was extracted from the frozen 36-task Q2 manifest. Fresh C (60), escape E (40) and sealed general F (60) manifests retain their recorded hashes. No candidate code or task manifest was modified.
