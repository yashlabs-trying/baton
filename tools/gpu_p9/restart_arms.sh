#!/usr/bin/env bash
set -e
pkill -x baton_c30 2>/dev/null || true
pkill -x baton_p8 2>/dev/null || true
sleep 1
cd /root/baton
nohup ./baton_c30 -config tools/gpu_p9/baton_c30_native.yaml >/tmp/c30n.log 2>&1 &
nohup ./baton_c30 -config tools/gpu_p9/baton_c30_raw.yaml >/tmp/c30r.log 2>&1 &
nohup ./baton_p8 -config tools/gpu_p9/baton_p8_native.yaml >/tmp/p8n.log 2>&1 &
nohup ./baton_p8 -config tools/gpu_p9/baton_p8_raw.yaml >/tmp/p8r.log 2>&1 &
sleep 2
for p in 8100 8101 8102 8103; do curl -s -o /dev/null -w "$p=%{http_code} " http://127.0.0.1:$p/healthz || true; done
echo
