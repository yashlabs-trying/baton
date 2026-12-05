#!/usr/bin/env bash
# R-4 local reproduction of the championship topology: client -> Baton ->
# OpenSSH -L tunnel -> vLLM-shaped upstream (uvicorn, 5 s keep-alive), plus a
# direct-over-tunnel arm. Real OpenSSH (sshd on 127.0.0.1:2222, ssh -vvv).
# No GPU, no internet path: the tunnel RTT is loopback. usage: run_local.sh OUT BATON BURSTS
set -uo pipefail
OUT=$1; BATON=$2; BURSTS=${3:-60}; HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$OUT"; cd "$OUT"
pids=(); cleanup() { kill "${pids[@]}" 2>/dev/null; }; trap cleanup EXIT
ssh-keygen -q -t ed25519 -N "" -f ./key <<< y >/dev/null 2>&1; ssh-keygen -q -t ed25519 -N "" -f ./hostkey <<< y >/dev/null 2>&1
mkdir -p ~/.ssh && cat ./key.pub >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys
mkdir -p /run/sshd
/usr/sbin/sshd -D -e -p 2222 -h "$OUT/hostkey" -o ListenAddress=127.0.0.1 -o PasswordAuthentication=no -o LogLevel=DEBUG1 2> sshd.log & pids+=($!)
UP_LOG="$OUT/upstream.jsonl" LATENCY_MS=${LATENCY_MS:-300} uvicorn --app-dir "$HERE" upstream:app --host 127.0.0.1 --port 18501 \
  --timeout-keep-alive 5 --log-level warning > upstream.log 2>&1 & pids+=($!)
sleep 1
ssh -vvv -N -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ExitOnForwardFailure=yes -i ./key -p 2222 \
  -L 18500:127.0.0.1:18501 root@127.0.0.1 2> ssh_tunnel.log & pids+=($!)
for _ in $(seq 50); do curl -s -o /dev/null http://127.0.0.1:18500/v1/models && break; sleep 0.2; done
cfg() { # cfg port idle
  cat > baton_$1.yaml <<YAML
server: {addr: "127.0.0.1:$1", request_timeout: 60s, profiles_dir: "$HERE/../../../profiles/models"}
auth: {required: true, tokens: [{token: "local", id: q, tenant: q}]}
model: {id: "qwen2.5-0.5b-instruct", execution: native}
backend: {name: vllm, type: openai, base_url: "http://127.0.0.1:18500", model: "qwen2.5-0.5b-instruct", timeout: 60s, $2
  connection_replay: {mode: off}, capabilities: {native_tool_parsing: true, usage: true, cancellation: true}}
reliability: {mode: strict}
security: {rate_limit_rps: 0, max_concurrent: 256, max_concurrent_per_tenant: 256, allowed_backend_hosts: ["127.0.0.1"]}
sessions: {enabled: false}
telemetry: {log_level: "info", metrics: true, transport_trace: true}
YAML
}
cfg 18511 "" ; cfg 18512 "idle_conn_timeout: 90s,"
"$BATON" -config baton_18511.yaml > baton_default4s.log 2>&1 & pids+=($!)
"$BATON" -config baton_18512.yaml > baton_idle90s.log 2>&1 & pids+=($!)
sleep 1
python3 "$HERE/driver.py" driver.jsonl "$BURSTS" ${C:-16} \
  direct_tunnel=http://127.0.0.1:18500 baton_default_4s=http://127.0.0.1:18511,local baton_idle_90s=http://127.0.0.1:18512,local | tee driver.log
