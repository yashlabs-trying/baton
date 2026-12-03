#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual3
export AICREDITS_API_KEY=$(sed -n 's/^AICREDITS_API_KEY=//p' /mnt/c/Users/yashs/AppData/Local/Temp/opencode/live_round1.env | tr -d '\r')
setsid /home/yashs/litellm-proxy-venv/bin/python tools/live_round2/auth_bridge.py >/tmp/q2_bridge.log 2>&1 < /dev/null &
sleep 1
curl -s -o /dev/null -w 'bridge=%{http_code}\n' http://127.0.0.1:8141/v1/messages || true
