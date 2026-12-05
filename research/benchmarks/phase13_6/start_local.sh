#!/bin/bash
set -e
ROOT=/mnt/c/Users/yashs/baton-qual8-real-agent-validation
pkill -f 'ssh.*18000:127' 2>/dev/null || true
sleep 1
# Pod endpoint and key redacted for publication; set them for a rerun.
nohup ssh -o StrictHostKeyChecking=no -o ExitOnForwardFailure=yes \
  -i "${POD_SSH_KEY:?set POD_SSH_KEY}" -p "${POD_SSH_PORT:?set POD_SSH_PORT}" \
  -N -L 18000:127.0.0.1:8000 "root@${POD_HOST:?set POD_HOST}" >/tmp/tunnel136.log 2>&1 &
sleep 3
cd "$ROOT"
pkill -x litellm 2>/dev/null || true
pkill -f 'baton_p13.6_linux_amd64' 2>/dev/null || true
sleep 1
nohup /home/yashs/.local/bin/litellm --config "$ROOT/research/lab-configs/phase136_litellm.yaml" --host 127.0.0.1 --port 18001 >/tmp/litellm136.log 2>&1 &
nohup "$ROOT/bin/baton_p13.6_linux_amd64" --config "$ROOT/research/lab-configs/phase136_baton_masi.yaml" >/tmp/baton136_masi.log 2>&1 &
nohup "$ROOT/bin/baton_p13.6_linux_amd64" --config "$ROOT/research/lab-configs/phase136_baton_off.yaml" >/tmp/baton136_off.log 2>&1 &
sleep 5
python3 - <<'PY'
import urllib.request, json
for name, url in [('direct','http://127.0.0.1:18000/v1/models'),('litellm','http://127.0.0.1:18001/v1/models'),('baton','http://127.0.0.1:18002/v1/models'),('baton_off','http://127.0.0.1:18003/v1/models')]:
    try:
        r=urllib.request.urlopen(url, timeout=15)
        print(name, r.status, r.read().decode()[:160])
    except Exception as e:
        print(name, 'ERR', e)
PY
