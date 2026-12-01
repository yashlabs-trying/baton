#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual3
export AICREDITS_API_KEY=$(sed -n 's/^AICREDITS_API_KEY=//p' /mnt/c/Users/yashs/AppData/Local/Temp/opencode/live_round1.env)
setsid /home/yashs/q3bin/baton_q3 -config reports/live-qualification-round1/configs/baton_aicredits.yaml >/tmp/baton_live.log 2>&1 < /dev/null &
sleep 2
curl -s -o /dev/null -w 'health=%{http_code}\n' http://127.0.0.1:8120/healthz || true
tail -5 /tmp/baton_live.log || true
