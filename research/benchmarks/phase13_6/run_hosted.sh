#!/bin/bash
set -e
export AICREDITS_API_KEY=$(cat /home/yashs/.aicredits136)
cd /mnt/c/Users/yashs/baton-qual8-real-agent-validation
IDS=c01,d01,t01,r01
for model in google/gemini-3.1-flash-lite mistralai/ministral-3b-2512; do
  slug=$(echo "$model" | tr '/.' '__')
  python3 research/benchmarks/phase13_6/runner.py --base-url https://api.aicredits.in/v1 --model "$model" --token "$AICREDITS_API_KEY" --manifest reports/phase13.6-real-validation/frozen_task_manifest.json --out "reports/phase13.6-real-validation/evidence/hosted_direct_${slug}.jsonl" --condition direct_hosted --ids "$IDS"
  python3 research/benchmarks/phase13_6/runner.py --base-url http://127.0.0.1:18005/v1 --model "$model" --token local --manifest reports/phase13.6-real-validation/frozen_task_manifest.json --out "reports/phase13.6-real-validation/evidence/hosted_litellm_${slug}.jsonl" --condition litellm_hosted --ids "$IDS"
  python3 research/benchmarks/phase13_6/runner.py --base-url http://127.0.0.1:18004/v1 --model "$model" --token local --manifest reports/phase13.6-real-validation/frozen_task_manifest.json --out "reports/phase13.6-real-validation/evidence/hosted_baton_${slug}.jsonl" --condition baton_hosted --ids "$IDS"
done
