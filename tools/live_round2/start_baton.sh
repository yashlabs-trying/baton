#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual3
export AICREDITS_API_KEY=$(sed -n 's/^AICREDITS_API_KEY=//p' /mnt/c/Users/yashs/AppData/Local/Temp/opencode/live_round1.env | tr -d '\r')
setsid /home/yashs/q3bin/baton_q3 -config reports/live-qualification-round2/configs/baton_outbound.yaml >/tmp/baton_r2.log 2>&1 < /dev/null &
sleep 2
curl -s -o /dev/null -w 'baton=%{http_code}\n' http://127.0.0.1:8122/healthz || true
tail -3 /tmp/baton_r2.log || true
