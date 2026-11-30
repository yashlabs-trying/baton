# GPU Environment (Live Run)

Date: 2026-11-29. Pod supplied by the user; no paid resources were initiated by this
work.

| Item | Value |
|---|---|
| GPU | NVIDIA RTX 2000 Ada Generation, 16,380 MiB |
| Driver / CUDA | 595.112.07 / 13.2 |
| Host RAM | 251 GB |
| Disk | 50 GB overlay |
| Python | 3.12.3 |
| vLLM | 0.34.0 (installed wheel) |
| Model | `Qwen/Qwen2.5-7B-Instruct-AWQ` (13.4 GB GPU memory) |
| Context | 8192 |
| Tool parser | `hermes`, `--enable-auto-tool-choice` |
| Gateway | `/tmp/baton`, Phase 1, Go 1.24.6 |
| Gateway mode | `strict`, native path for A/F; `strict`, raw path for E |

Server command used:

```bash
/workspace/venv/bin/vllm serve Qwen/Qwen2.5-7B-Instruct-AWQ \
  --served-model-name qwen2.5-7b-instruct-awq \
  --enable-auto-tool-choice --tool-call-parser hermes \
  --max-model-len 8192 --gpu-memory-utilization 0.9 \
  --host 127.0.0.1 --port 8000
```

Gateway commands:

```bash
# native (F)
/tmp/baton -config configs/pod7bg.yaml

# raw (E), separate port
/tmp/baton -config configs/pod7bg_raw.yaml
```

The live engine version differs from the source-analysis pin (`e3844846`). This is
recorded in every GPU report so the comparison is not misrepresented as same-commit.

## Phase 1.5 controlled run (2026-11-29)

New pod (same GPU model), vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ. Server started with
--seed 42; task requests explicitly used seed=123, temperature=0 for the controlled
matrix. Conditions A, F, B (Baton-rendered prompt direct to /v1/completions), E without
regeneration, B+regen, and E with R4 were run on the same 50-task manifest. Artifacts in

eports/phase15/; service processes were stopped after the run.
