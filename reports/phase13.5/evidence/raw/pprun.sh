#!/bin/bash
set -u
cd /home/claude/p13/harness
pkill -f 'loadharness -mode mock'; pkill -f 'baton-'; pkill -f 'litellm --config'; sleep 1
setsid /home/claude/p13/bin/loadharness -mode mock -addr 127.0.0.1:18000 > mock_pp.log 2>&1 &
setsid /home/claude/p13/bin/baton-base -config baton-sweep-base.yaml > /dev/null 2>&1 &
setsid /home/claude/p13/bin/baton-head -config baton-sweep-final.yaml > /dev/null 2>&1 &
setsid /home/claude/p13/bin/baton-p135 -config pp-p135-off.yaml > /dev/null 2>&1 &
setsid /home/claude/p13/bin/baton-p135 -config pp-p135-on.yaml > /dev/null 2>&1 &
setsid env LITELLM_MASTER_KEY="$(cat litellm.key)" /home/claude/p13/litellm-venv/bin/litellm --config litellm.yaml --host 127.0.0.1 --port 18400 --num_workers 1 > litellm_pp.log 2>&1 &
for i in $(seq 1 40); do sleep 2; c=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:18400/v1/chat/completions -H "Authorization: Bearer $(cat litellm.key)" -H 'Content-Type: application/json' -d '{"model":"qwen2.5-7b-instruct-awq","messages":[{"role":"user","content":"hi"}]}'); [ "$c" = 200 ] && break; done
P() { pgrep -f "$1" | head -1; }
/home/claude/p13/bin/loadharness -mode drive -cell-time 3s -min-requests 15 -sizes 1KiB,100KiB,1MiB,8MiB,32MiB -conc 1,8,64 -max-inflight-bytes 536870912 \
  -target E_direct=http://127.0.0.1:18000,pid=$(P 'loadharness -mode mock') \
  -target A_pre_p13=http://127.0.0.1:18091,pid=$(P 'baton-base -config') \
  -target B_p13=http://127.0.0.1:18095,pid=$(P 'baton-head -config') \
  -target C_p135_off=http://127.0.0.1:18096,pid=$(P 'pp-p135-off.yaml') \
  -target D_p135_on=http://127.0.0.1:18098,pid=$(P 'pp-p135-on.yaml') \
  -target F_litellm=http://127.0.0.1:18400,pid=$(P 'litellm --config'),authfile=/home/claude/p13/harness/litellm.key \
  -out pp_results.jsonl
echo PPDONE
