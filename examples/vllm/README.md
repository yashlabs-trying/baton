# vLLM

The setup Baton was live-qualified on: vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ,
Hermes tool parser, prefix caching, one 16 GB GPU.

```bash
# 1. vLLM (GPU host)
vllm serve Qwen/Qwen2.5-7B-Instruct-AWQ \
  --served-model-name qwen2.5-7b-instruct-awq \
  --max-model-len 16384 \
  --enable-auto-tool-choice --tool-call-parser hermes \
  --enable-prefix-caching \
  --host 127.0.0.1 --port 8000

# 2. Baton (same host, from the repository or archive root)
export BATON_TOKEN=dev-token
./baton -config examples/vllm/baton.yaml

# 3. check
BATON_TOKEN=dev-token BATON_MODEL=qwen2.5-7b-instruct-awq bash examples/curl/requests.sh
```

Points that matter:

- `backend.model` must equal vLLM's `--served-model-name`; clients may send
  the profile id, the served name, `default`, or any `model.aliases` entry.
- Tool calls require vLLM's `--enable-auto-tool-choice` and a
  `--tool-call-parser` matching the model (Hermes for Qwen2.5).
- For a model without a shipped profile, see
  [`../configurations/custom-model/`](../configurations/custom-model/).
- The same Docker setup exists in
  [`../../deploy/docker-compose.yaml`](../../deploy/docker-compose.yaml)
  (`docker compose --profile gpu up`).

This page's commands match the qualification run's recorded vLLM command
(`reports/final-qualification/REPRODUCIBILITY.md`); they were not re-run for
0.3.0-rc.1 (no GPU was available during release preparation).
