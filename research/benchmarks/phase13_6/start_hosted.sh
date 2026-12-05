#!/bin/bash
set -e
ROOT=/mnt/c/Users/yashs/baton-qual8-real-agent-validation
export AICREDITS_API_KEY=$(cat /home/yashs/.aicredits136)
pkill -f 'baton_p13.6_linux_amd64 --config .*phase136_aicredits' 2>/dev/null || true
pkill -f 'litellm --config .*phase136_litellm_hosted' 2>/dev/null || true
sleep 1
nohup "$ROOT/bin/baton_p13.6_linux_amd64" --config "$ROOT/research/lab-configs/phase136_aicredits.yaml" >/tmp/baton136_hosted.log 2>&1 &
nohup /home/yashs/.local/bin/litellm --config "$ROOT/research/lab-configs/phase136_litellm_hosted.yaml" --host 127.0.0.1 --port 18005 >/tmp/litellm136_hosted.log 2>&1 &
sleep 10
python3 - <<'PY'
import urllib.request
for n,u in [('baton','http://127.0.0.1:18004/v1/models'),('litellm','http://127.0.0.1:18005/v1/models')]:
 try:
  print(n, urllib.request.urlopen(u,timeout=20).read().decode()[:300])
 except Exception as e: print(n,'ERR',e)
PY
