# Phase 11 — Adaptive Inference Intelligence

Start with `00_EXECUTIVE_VERDICT.md`; the answers to the 52 executive questions are in `29_FINAL_PHASE11_VERDICT.md`.

Machine-readable artifacts are at this directory's top level; raw evidence and the scripts that produced it are in `evidence/`. Regenerate artifacts from the repository root with:

```
python3 -I reports/phase11/evidence/scripts/build_phase11_artifacts.py
go run ./tools/phase11/masi_binding_replay -out reports/phase11/evidence/masi_binding_replay_after.jsonl
go run ./tools/phase11/routesim -seeds 5 -out reports/phase11/evidence/cache_routing_results.jsonl
go run ./tools/phase11/context_accuracy -out reports/phase11/evidence/context_accounting_results.jsonl
BATON_SOAK=1 BATON_SOAK_OUT=reports/phase11/evidence/session_resource_results.jsonl go test ./internal/gateway -run TestPhase11Soak
```

Labels used throughout: **local** (measured on this machine), **local_mock_replicas**, **real_vllm_counts** (replay of recorded Phase 10.7 engine outputs), **simulated** (routesim model). Nothing here is a new GPU measurement.

Example configuration (all off by default):

```yaml
sessions:
  enabled: true
  sqlite_path: baton.db
  agent_headers: true            # X-Claude-Code-Session-Id, Session-Id, X-Session-Id
context:
  mode: observe
  track_sessions: 65536          # ~121 B each
backend:
  name: vllm
  model: qwen2.5-7b-instruct-awq
  replicas:
    - {name: gpu-a, base_url: "http://10.0.0.11:8000"}
    - {name: gpu-b, base_url: "http://10.0.0.12:8000"}
  routing: {policy: cache_load, switch_margin_tokens: 1024, cooldown: 5s}
  cache_isolation: {mode: tenant, key_env: BATON_CACHE_SALT_KEY}
security:
  allowed_backend_hosts: ["10.0.0.11", "10.0.0.12"]
```
