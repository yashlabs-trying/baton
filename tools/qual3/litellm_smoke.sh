#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual3
pids=()
cleanup() { for p in "${pids[@]:-}"; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
/home/yashs/q3bin/mock_q3 -addr 127.0.0.1:9000 >/tmp/mock.log 2>&1 & pids+=($!)
LITELLM_LOCAL_MODEL_COST_MAP=True LITELLM_TELEMETRY=False /home/yashs/litellm-proxy-venv/bin/python -m litellm.proxy.proxy_cli \
  --config reports/qualification3/evidence/perf/litellm.yaml --host 127.0.0.1 --port 4000 >/tmp/litellm_q3.log 2>&1 & pids+=($!)
for i in $(seq 1 60); do
  code=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:4000/health/readiness || true)
  [ "$code" = "200" ] && break
  sleep 1
done
echo "proxy readiness=$code"
/home/yashs/q3bin/loadgen_q3 -url http://127.0.0.1:4000/v1/chat/completions -model ok -n 20 -c 2 -prompt 1024 2>&1 | grep -E '"ok"|"p50"|"errors"' | head -5 || true
