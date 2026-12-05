#!/usr/bin/env bash
set -u
R=/home/yashs/baton65-research
V=$R/venv-litellm
mkdir -p /tmp/gwhome "$R/results/phase65/rust"
$R/harness/bin/mock -addr 127.0.0.1:9000 >"$R/logs/mock_rust.log" 2>&1 &
MP=$!
env -i PATH=/usr/bin:/bin:$V/bin HOME=/tmp/gwhome LANG=C.UTF-8 \
  TOKIO_WORKER_THREADS=1 PORT=4200 HOST=127.0.0.1 \
  LITELLM_CONFIG=$R/configs/rust_gateway.yaml RUST_LOG=warn \
  $V/bin/litellm-gateway >"$R/logs/rust.log" 2>&1 &
RP=$!
sleep 3
for spec in "ok false false" "tool false true" "ok true false" "ptool_noindex true true"; do
  set -- $spec
  model=$1; stream=$2; tools=$3
  args="-model $model -n 2 -timeout 20s"
  [ "$stream" = true ] && args="$args -stream"
  [ "$tools" = true ] && args="$args -tools"
  echo "--- rust $model stream=$stream tools=$tools"
  taskset -c 1 $R/harness/bin/loadgen -url http://127.0.0.1:4200/v1/chat/completions $args 2>&1 | tail -25
done
kill $RP $MP 2>/dev/null
wait 2>/dev/null
