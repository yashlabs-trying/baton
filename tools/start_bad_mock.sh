#!/usr/bin/env bash
set -euo pipefail
setsid /home/yashs/litellm-proxy-venv/bin/python /mnt/c/Users/yashs/baton-qual4/tools/bad_mock.py >/tmp/p9_bad_mock.log 2>&1 < /dev/null &
sleep 1
curl -s -o /dev/null -w 'mock=%{http_code}\n' -X POST http://127.0.0.1:8133/v1/chat/completions -H 'Content-Type: application/json' -d '{}' || true
