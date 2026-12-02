#!/bin/bash
set -u
export PATH="$HOME/go-sdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
export GOCACHE="$HOME/.cache/go-build"
source ~/baton-venv/bin/activate
cd /mnt/c/Users/yashs/baton || exit 1
OC=/mnt/c/Users/yashs/AppData/Local/Microsoft/WinGet/Packages/OpenJS.NodeJS_Microsoft.Winget.Source_8wekyb3d8bbwe/node-v26.7.0-win-x64/node_modules/opencode-ai/bin/opencode.exe
TASK=/mnt/c/Users/yashs/baton/tests/live/opencode/task
rm -rf "$TASK"; mkdir -p "$TASK"
printf 'task: create hello.py\n' > "$TASK/README.md"
git -C "$TASK" init -q 2>/dev/null || true

pkill -f "llama_cpp.server" 2>/dev/null || true
pkill -f "/tmp/baton " 2>/dev/null || true
sleep 1
python -m llama_cpp.server --model /home/yashs/models/qwen2.5-0.5b-instruct-q4_k_m.gguf \
  --host 127.0.0.1 --port 8001 --n_ctx 16384 --n_threads 4 --n_batch 256 \
  > reports/phase1/opencode_llama.log 2>&1 &
LPID=$!
for i in $(seq 1 90); do curl -fsS http://127.0.0.1:8001/v1/models >/dev/null 2>&1 && break; sleep 1; done
go build -o /tmp/baton ./cmd/gateway || exit 1
rm -f baton-cpu.db*
BATON_TOKEN=testtoken /tmp/baton -config configs/llamacpp.yaml -addr 127.0.0.1:8080 > reports/phase1/opencode_baton.log 2>&1 &
BPID=$!
for i in $(seq 1 60); do curl -fsS http://127.0.0.1:8090/healthz >/dev/null 2>&1 && break; curl -fsS http://127.0.0.1:8080/healthz >/dev/null 2>&1 && break; sleep 1; done
if ! curl -fsS http://127.0.0.1:8080/readyz >/dev/null 2>&1; then
  echo "gateway not ready"; tail -20 reports/phase1/opencode_baton.log; kill $BPID $LPID; exit 1
fi

cp tests/live/opencode/opencode.json "$TASK/opencode.json"
set +e
timeout 300 "$OC" run --pure --print-logs --log-level WARN --format json \
  --dir 'C:\Users\yashs\baton\tests\live\opencode\task' \
  --model 'baton/qwen2.5-0.5b-instruct' \
  "Create a file named hello.py whose only line is: print(\"hello\"). Use the tools available to you." \
  > reports/phase1/opencode_run.log 2> reports/phase1/opencode_run.err
RC=$?
set -e
echo "opencode_exit=$RC"
echo "--- files ---"
find "$TASK" -maxdepth 2 -type f | sort
if [ -f "$TASK/hello.py" ]; then echo "--- hello.py ---"; cat "$TASK/hello.py"; fi
curl -sS http://127.0.0.1:8080/metrics > reports/phase1/opencode_metrics.txt || true
kill $BPID $LPID 2>/dev/null || true
wait $BPID 2>/dev/null || true
wait $LPID 2>/dev/null || true
echo "--- opencode stderr tail ---"
tail -15 reports/phase1/opencode_run.err || true
echo "--- opencode stdout tail ---"
tail -20 reports/phase1/opencode_run.log || true
