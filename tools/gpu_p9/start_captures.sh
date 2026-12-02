#!/usr/bin/env bash
set -euo pipefail
cd /root/baton
python3 tools/gpu_p9/capture_proxy.py --port 8130 --label direct --upstream http://127.0.0.1:8000 --out /root/baton/captures_direct.jsonl >/tmp/cap_direct.log 2>&1 &
python3 tools/gpu_p9/capture_proxy.py --port 8131 --label litellm --upstream http://127.0.0.1:8000 --out /root/baton/captures_litellm.jsonl >/tmp/cap_litellm.log 2>&1 &
python3 tools/gpu_p9/capture_proxy.py --port 8132 --label baton_native --upstream http://127.0.0.1:8000 --out /root/baton/captures_baton_native.jsonl >/tmp/cap_bn.log 2>&1 &
python3 tools/gpu_p9/capture_proxy.py --port 8133 --label baton_raw --upstream http://127.0.0.1:8000 --out /root/baton/captures_baton_raw.jsonl >/tmp/cap_br.log 2>&1 &
sleep 1
