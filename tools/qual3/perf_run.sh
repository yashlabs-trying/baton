#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual3
RAW=reports/qualification3/evidence/perf/raw
mkdir -p "$RAW"
rm -f "$RAW"/*.json "$RAW"/*.csv "$RAW"/meta.tsv
META="$RAW/meta.tsv"
printf 'arm\tworkload\tsize\tstream\tconc\trepeat\tn\tok\terrors\twall_s\trps\tp50_ms\tp95_ms\tp99_ms\tcpu_ticks\trss_kb\n' > "$META"
pids=()
cleanup() { for p in "${pids[@]:-}"; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT

/home/yashs/q3bin/mock_q3 -addr 127.0.0.1:9000 >/tmp/mock.log 2>&1 & MOCK_PID=$!; pids+=($MOCK_PID)
/home/yashs/q3bin/goref_q3 -addr 127.0.0.1:4100 -routes reports/qualification3/evidence/perf/routes.json >/tmp/goref.log 2>&1 & A_PID=$!; pids+=($A_PID)
LITELLM_LOCAL_MODEL_COST_MAP=True LITELLM_TELEMETRY=False /home/yashs/litellm-proxy-venv/bin/python -m litellm.proxy.proxy_cli \
  --config reports/qualification3/evidence/perf/litellm.yaml --host 127.0.0.1 --port 4000 >/tmp/litellm_q3.log 2>&1 & B_PID=$!; pids+=($B_PID)
/home/yashs/q3bin/baton_q2base -config reports/qualification3/evidence/perf/baton_C66.yaml >/tmp/batonC.log 2>&1 & C_PID=$!; pids+=($C_PID)
/home/yashs/q3bin/baton_q3 -config reports/qualification3/evidence/perf/baton_D.yaml >/tmp/batonD.log 2>&1 & D_PID=$!; pids+=($D_PID)
/home/yashs/q3bin/baton_q3 -config reports/qualification3/evidence/perf/baton_E.yaml >/tmp/batonE.log 2>&1 & E_PID=$!; pids+=($E_PID)
sleep 2
for i in $(seq 1 60); do
  code=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:4000/health/readiness || true)
  [ "$code" = "200" ] && break
  sleep 1
done
for u in 8100 8101 8102; do curl -sf "http://127.0.0.1:$u/healthz" >/dev/null; done

pid_of() { case "$1" in A) echo $A_PID;; B) echo $B_PID;; C) echo $C_PID;; D) echo $D_PID;; E) echo $E_PID;; esac; }
ticks() { awk '{print $14+$15}' "/proc/$1/stat"; }
rss() { awk '/VmHWM/{print $2}' "/proc/$1/status"; }

declare -A URL MODEL
URL[A]="http://127.0.0.1:4100/v1/chat/completions"; MODEL[A]=ok
URL[B]="http://127.0.0.1:4000/v1/chat/completions"; MODEL[B]=ok
URL[C]="http://127.0.0.1:8100/v1/chat/completions"; MODEL[C]=mock
URL[D]="http://127.0.0.1:8101/v1/chat/completions"; MODEL[D]=mock
URL[E]="http://127.0.0.1:8102/v1/chat/completions"; MODEL[E]=prov/mock

run_one() {
  local arm=$1 label=$2 size=$3 stream=$4 conc=$5 rep=$6 n=$7
  local pid before after outfile
  pid=$(pid_of "$arm")
  before=$(ticks "$pid")
  outfile="$RAW/${arm}_${label}_r${rep}"
  if [ "$stream" = "true" ]; then
    /home/yashs/q3bin/loadgen_q3 -url "${URL[$arm]}" -model "${MODEL[$arm]}" -n "$n" -c "$conc" -prompt "$size" -stream -usage -out "$outfile" > "$outfile.stdout" 2>&1
  else
    /home/yashs/q3bin/loadgen_q3 -url "${URL[$arm]}" -model "${MODEL[$arm]}" -n "$n" -c "$conc" -prompt "$size" -out "$outfile" > "$outfile.stdout" 2>&1
  fi
  after=$(ticks "$pid")
  python3 - "$META" "$arm" "$label" "$size" "$stream" "$conc" "$rep" "$n" "$((after-before))" "$(rss "$pid")" "$outfile.json" <<'PY'
import json,sys
meta,arm,label,size,stream,conc,rep,n,dticks,rss,path=sys.argv[1:]
with open(path) as f: s=json.load(f)
with open(meta,'a') as f:
    f.write(f"{arm}\t{label}\t{size}\t{stream}\t{conc}\t{rep}\t{n}\t{s.get('ok',0)}\t{len(s.get('errors',{}))}\t{s.get('wall_s',0)}\t{s.get('rps',0)}\t{s.get('p50_ms',-1)}\t{s.get('p95_ms',-1)}\t{s.get('p99_ms',-1)}\t{dticks}\t{rss}\n")
PY
}

for rep in 1 2; do
  for size in 1024 102400; do
    for arm in A B C D E; do run_one "$arm" "small_$size" "$size" false 1 "$rep" 200; done
  done
  for arm in A B C D E; do run_one "$arm" "large_1MiB" 1048576 false 1 "$rep" 60; done
  for arm in A B C D E; do run_one "$arm" "large_4MiB" 4194304 false 1 "$rep" 20; done
  for arm in A B C D E; do run_one "$arm" "stream_1KiB_c1" 1024 true 1 "$rep" 100; done
  for arm in A B C D E; do run_one "$arm" "concurrent_c64" 1024 false 64 "$rep" 800; done
done

# Overload: open loop 2000 rps for 5s.
for arm in A D E; do
  pid=$(pid_of "$arm"); before=$(ticks "$pid")
  out="$RAW/${arm}_overload"
  /home/yashs/q3bin/loadgen_q3 -url "${URL[$arm]}" -model "${MODEL[$arm]}" -rate 2000 -d 5s -prompt 1024 -out "$out" > "$out.stdout" 2>&1 || true
  after=$(ticks "$pid")
  python3 - "$META" "$arm" "overload" 1024 false 1 1 0 "$((after-before))" "$(rss "$pid")" "$out.json" <<'PY'
import json,sys
meta,arm,label,size,stream,conc,rep,n,dticks,rss,path=sys.argv[1:]
with open(path) as f: s=json.load(f)
with open(meta,'a') as f:
    f.write(f"{arm}\t{label}\t{size}\t{stream}\t{conc}\t{rep}\t{s.get('ok',0)+len(s.get('errors',{}))}\t{s.get('ok',0)}\t{len(s.get('errors',{}))}\t{s.get('wall_s',0)}\t{s.get('rps',0)}\t{s.get('p50_ms',-1)}\t{s.get('p95_ms',-1)}\t{s.get('p99_ms',-1)}\t{dticks}\t{rss}\n")
PY
done
echo "perf run complete"
