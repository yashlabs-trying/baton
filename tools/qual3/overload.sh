#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual3
RAW=reports/qualification3/evidence/perf/raw
pids=()
cleanup() { for p in "${pids[@]:-}"; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
/home/yashs/q3bin/mock_q3 -addr 127.0.0.1:9000 >/tmp/mock.log 2>&1 & pids+=($!)
/home/yashs/q3bin/goref_q3 -addr 127.0.0.1:4100 -routes reports/qualification3/evidence/perf/routes.json >/tmp/goref.log 2>&1 & pids+=($!)
/home/yashs/q3bin/baton_q3 -config reports/qualification3/evidence/perf/baton_D.yaml >/tmp/batonD.log 2>&1 & pids+=($!)
/home/yashs/q3bin/baton_q3 -config reports/qualification3/evidence/perf/baton_E.yaml >/tmp/batonE.log 2>&1 & pids+=($!)
sleep 2
for spec in "A 4100 ok" "D 8101 mock" "E 8102 prov/mock"; do
  set -- $spec
  out="$RAW/${1}_overload10k"
  /home/yashs/q3bin/loadgen_q3 -url "http://127.0.0.1:${2}/v1/chat/completions" -model "${3}" -rate 10000 -d 5s -prompt 1024 -out "$out" > "$out.stdout" 2>&1 || true
  python3 - "$out.json" "$1" <<'PY'
import json,sys
s=json.load(open(sys.argv[1]))
print(sys.argv[2],"ok",s.get("ok"),"status",s.get("status"),"p99",(s.get("lat_ms") or {}).get("p99"),"rps",round(s.get("ok_rps",0),1))
PY
done
