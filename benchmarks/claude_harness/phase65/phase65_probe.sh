#!/usr/bin/env bash
set -u
cd /home/yashs/baton65-research
mode=${1:-ptool_noindex}
harness/bin/mock -addr 127.0.0.1:9000 >logs/mock.log 2>&1 &
mockpid=$!
harness/bin/baton -config "configs/baton_${mode}.yaml" >"logs/baton_${mode}.log" 2>&1 &
batonpid=$!
sleep 1.5
curl -s -i -X POST http://127.0.0.1:8100/v1/chat/completions \
  -H "Authorization: Bearer sk-bench-1234" \
  -H "Content-Type: application/json" \
  --data-binary "{\"model\":\"${mode}\",\"messages\":[{\"role\":\"user\",\"content\":\"x\"}],\"stream\":true,\"tools\":[{\"type\":\"function\",\"function\":{\"name\":\"get_weather\",\"parameters\":{\"type\":\"object\",\"properties\":{\"city\":{\"type\":\"string\"}},\"required\":[\"city\"]}}}]}" | head -20
echo
echo "--- baton log ---"
cat "logs/baton_${mode}.log"
echo "--- mock log ---"
tail -5 logs/mock.log
kill "$batonpid" "$mockpid" 2>/dev/null
wait 2>/dev/null
