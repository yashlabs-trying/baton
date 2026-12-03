#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual3
pids=()
cleanup() { for p in "${pids[@]:-}"; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
/home/yashs/q3bin/mock_q3 -addr 127.0.0.1:9000 >/tmp/mock.log 2>&1 & pids+=($!)
/home/yashs/q3bin/goref_q3 -addr 127.0.0.1:4100 -routes reports/qualification3/evidence/perf/routes.json >/tmp/goref.log 2>&1 & pids+=($!)
/home/yashs/q3bin/baton_q3 -config reports/qualification3/evidence/perf/baton_D.yaml >/tmp/batonD.log 2>&1 & pids+=($!)
/home/yashs/q3bin/baton_q3 -config reports/qualification3/evidence/perf/baton_E.yaml >/tmp/batonE.log 2>&1 & pids+=($!)
sleep 2
for u in http://127.0.0.1:8101/healthz http://127.0.0.1:8102/healthz; do
  echo -n "$u "; curl -s -o /dev/null -w '%{http_code}\n' "$u" || true
done
for spec in "4100 ok" "8101 mock" "8102 prov/mock"; do
  set -- $spec
  echo "=== $2 via $1 ==="
  /home/yashs/q3bin/loadgen_q3 -url "http://127.0.0.1:$1/v1/chat/completions" -model "$2" -n 20 -c 2 -prompt 1024 2>&1 | grep -E '"requests"|"ok"|"p50|"p95|"p99|"error' | head -10 || true
done


