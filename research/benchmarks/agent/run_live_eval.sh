#!/bin/bash
set -u
export PATH="$HOME/go-sdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
export GOCACHE="$HOME/.cache/go-build"
source ~/baton-venv/bin/activate
cd /mnt/c/Users/yashs/baton || exit 1

pkill -f "llama_cpp.server" 2>/dev/null || true
pkill -f "/tmp/baton " 2>/dev/null || true
sleep 1

python -m llama_cpp.server \
  --model /home/yashs/models/qwen2.5-0.5b-instruct-q4_k_m.gguf \
  --host 127.0.0.1 --port 8001 \
  --n_ctx 4096 --n_threads 4 --n_batch 256 \
  > reports/phase1/live_llama_server.log 2>&1 &
LPID=$!
for i in $(seq 1 90); do
  curl -fsS http://127.0.0.1:8001/v1/models >/dev/null 2>&1 && break
  sleep 1
done
if ! curl -fsS http://127.0.0.1:8001/v1/models >/dev/null 2>&1; then
  echo "llama server failed"; tail -30 reports/phase1/live_llama_server.log; kill $LPID; exit 1
fi

go build -o /tmp/baton ./cmd/gateway || exit 1
rm -f baton-cpu.db baton-cpu.db-shm baton-cpu.db-wal
export BATON_TOKEN=testtoken
/tmp/baton -config configs/llamacpp.yaml -addr 127.0.0.1:8090 > reports/phase1/live_baton.log 2>&1 &
BPID=$!
for i in $(seq 1 60); do
  curl -fsS http://127.0.0.1:8090/healthz >/dev/null 2>&1 && break
  sleep 1
done
if ! curl -fsS http://127.0.0.1:8090/readyz >/dev/null 2>&1; then
  echo "baton failed"; tail -30 reports/phase1/live_baton.log; kill $BPID $LPID; exit 1
fi

echo "=== live protocol smoke (non-stream + stream) ==="
for f in tests/live/request_edit.json tests/live/stream_request.json; do
  echo "--- $f"
  curl -sS -N -m 240 -H "Authorization: Bearer testtoken" -H "Content-Type: application/json" \
    --data @"$f" http://127.0.0.1:8090/v1/chat/completions > "reports/phase1/live_$(basename "$f" .json).out" || true
  head -c 400 "reports/phase1/live_$(basename "$f" .json).out"; echo
done

echo "=== agent eval ==="
BATON_URL=http://127.0.0.1:8090 BATON_TOKEN=testtoken python3 research/benchmarks/agent/cpu_agent_eval.py
RC=$?
curl -sS http://127.0.0.1:8090/metrics > reports/phase1/live_metrics.txt || true
kill $BPID $LPID 2>/dev/null || true
wait $BPID 2>/dev/null || true
wait $LPID 2>/dev/null || true
echo "exit=$RC"
exit $RC
