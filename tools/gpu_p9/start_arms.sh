#!/usr/bin/env bash
set -euo pipefail
cd /root/baton
mkdir -p captures
for pair in direct:8130:captures/direct.jsonl litellm:8131:captures/litellm.jsonl c30n:8132:captures/c30n.jsonl p8n:8133:captures/p8n.jsonl c30r:8134:captures/c30r.jsonl p8r:8135:captures/p8r.jsonl; do
 IFS=: read label port out <<< "$pair"
 nohup python3 tools/gpu_p9/capture_proxy.py --port "$port" --label "$label" --upstream http://127.0.0.1:8000 --out "/root/baton/$out" >/tmp/cap_$label.log 2>&1 &
done
sleep 1
nohup ./baton_c30 -config tools/gpu_p9/baton_c30_native.yaml >/tmp/c30n.log 2>&1 &
nohup ./baton_c30 -config tools/gpu_p9/baton_c30_raw.yaml >/tmp/c30r.log 2>&1 &
nohup ./baton_p8 -config tools/gpu_p9/baton_p8_native.yaml >/tmp/p8n.log 2>&1 &
nohup ./baton_p8 -config tools/gpu_p9/baton_p8_raw.yaml >/tmp/p8r.log 2>&1 &
sleep 2
for p in 8100 8101 8102 8103; do curl -s -o /dev/null -w "$p=%{http_code} " http://127.0.0.1:$p/healthz || true; done; echo
