#!/bin/bash
ROOT=/mnt/c/Users/yashs/baton-qual8-real-agent-validation
cd "$ROOT"
pkill -f 'mock_server.py' 2>/dev/null || true
pkill -f 'baton_p13.6_linux_amd64 --config .*mock_baton' 2>/dev/null || true
pkill -f 'litellm --config .*mock_litellm' 2>/dev/null || true
sleep 1
nohup python3 research/benchmarks/phase13_6/mock_server.py >/tmp/mock136.log 2>&1 &
nohup "$ROOT/bin/baton_p13.6_linux_amd64" --config "$ROOT/research/lab-configs/phase136_mock_baton.yaml" >/tmp/baton136_mock.log 2>&1 &
nohup /home/yashs/.local/bin/litellm --config "$ROOT/research/lab-configs/phase136_mock_litellm.yaml" --host 127.0.0.1 --port 18008 >/tmp/litellm136_mock.log 2>&1 &
sleep 8
for u in 19000 18007 18008; do curl -s -o /dev/null -w "$u %{http_code}\n" http://127.0.0.1:$u/v1/models; done
