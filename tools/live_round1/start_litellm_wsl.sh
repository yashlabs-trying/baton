#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual3
export AICREDITS_API_KEY=$(sed -n 's/^AICREDITS_API_KEY=//p' /mnt/c/Users/yashs/AppData/Local/Temp/opencode/live_round1.env)
export LITELLM_LOCAL_MODEL_COST_MAP=True
export LITELLM_TELEMETRY=False
setsid /home/yashs/litellm-proxy-venv/bin/python -m litellm.proxy.proxy_cli --config reports/live-qualification-round1/configs/litellm_aicredits.yaml --host 0.0.0.0 --port 4001 >/tmp/litellm_live.log 2>&1 < /dev/null &
for i in $(seq 1 40); do code=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:4001/health/readiness || true); [ "$code" = "200" ] && break; sleep 1; done
echo readiness=$code
tail -5 /tmp/litellm_live.log || true
