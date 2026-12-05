#!/bin/bash
# start all gateways (idempotent: kills previous instances first)
cd /workspace/fq; mkdir -p logs
pkill -f 'bin/baton -config' ; pkill -f 'bin/bifrost' ; pkill -f 'litellm --config'; sleep 1
for n in baton_transparent baton_repair baton_k8 baton_k16; do
  nohup bin/baton -config conf/$n.yaml > logs/$n.log 2>&1 &
done
nohup bin/bifrost -app-dir /workspace/fq/bifrost_app -port 8080 -host 127.0.0.1 -log-level info > logs/bifrost.log 2>&1 &
nohup /workspace/litellm-venv/bin/litellm --config conf/litellm.yaml --port 4000 --host 127.0.0.1 > logs/litellm.log 2>&1 &
sleep 2; echo started
