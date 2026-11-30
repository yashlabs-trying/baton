# BatonBench

Independent comparative qualification kit for inference gateways. Standard-library
Python only; it never imports Baton packages.

## Conditions

| Condition | Meaning |
|---|---|
| `direct` | Client → model/backend, no gateway |
| `litellm` | Client → LiteLLM → same backend (enabled only when a URL is supplied) |
| `baton` | Client → Baton → same backend, recovery disabled |
| `baton_recovery` | Client → Baton → same backend, bounded recovery enabled |

## Profiles

| Profile | Duration | Purpose |
|---|---|---|
| `local` | ≤ 20 min | Mock backend, CPU, frequent development |
| `qualification` | ≤ 300 min | Shared real backend, all competitors, frozen gates |
| `championship` | 12–15 h | Sealed tasks; not run during development |

Qualification requires `--allow-qualification`; championship requires
`--allow-championship`. Sealed tasks are not embedded in this repository.

## Quick start

```bash
go build -o bin/baton ./cmd/gateway
python -m benchmarks.batonbench --profile local --conditions direct,baton,baton_recovery
```

Results are written to `reports/batonbench/<profile>-<timestamp>/`:

- `manifest.json` — conditions, tasks, profile, environment
- `results.json` / `performance.json` — raw evidence
- `mock_state.json` — every mock request and attempt count
- `REPORT.md` — verdicts, per-suite tables, recovery evidence, diagnosis

LiteLLM is only tested when a live endpoint is provided:

```bash
python -m benchmarks.batonbench --profile local \
  --conditions direct,litellm,baton,baton_recovery \
  --litellm-url http://127.0.0.1:4000
```

Set `LITELLM_API_KEY` and `LITELLM_MODEL` for authenticated or aliased proxies.
The backend URL for direct/Baton is the local mock; for qualification, point the
mock replacement at the shared inference backend.

## Reproduce one failure

```bash
python -m benchmarks.batonbench --profile local --conditions baton --task r_malformed --suites recovery
```

## What the local profile proves

- Protocol preservation, streaming integrity, tool-call equivalence, agent
  multi-turn behavior, recovery controls, fault mapping, auth/size/redaction.
- Client-observed gateway overhead against a deterministic mock.
- It does **not** prove model quality, GPU efficiency, LiteLLM parity, SGLang
  compatibility, or Claude Code/Codex compatibility.

## Gates

Frozen in `profiles.py`. Do not change thresholds after observing results for
the same run. The report issues separate verdicts for correctness, recovery,
performance, reliability, security, compatibility, and resource efficiency.
