#!/usr/bin/env bash
# Idle CPU and RSS of each arm over 60 s with no traffic (after a 5 s warm burst).
cd /home/claude/research; H=harness/svc.sh
$H stopall >/dev/null 2>&1; sleep 1; $H start mock
echo "{" > results/idle_cpu.json
first=1
for arm in goref rust litellm_litellm_B_minimal litellm_litellm_C_resilience; do
  port=4100; case $arm in litellm_*) port=4000;; rust) port=4200;; esac
  t0=$(date +%s.%N); $H start $arm; t1=$(date +%s.%N)
  taskset -c 1 harness/bin/loadgen -url http://127.0.0.1:$port/v1/chat/completions -model ok -c 2 -d 5s >/dev/null
  sleep 5
  r=$(python3 - "$arm" <<'PY'
import sys,time,json
sys.path.insert(0,"/home/claude/research/harness")
from bench import sample
pid=int(open(f"/home/claude/research/logs/{sys.argv[1]}.pid").read())
c0,r0,_=sample(pid); time.sleep(60); c1,r1,_=sample(pid)
print(json.dumps({"idle_cpu_pct":round(100*(c1-c0)/60,3),"rss_mib":r1>>20}))
PY
)
  [ $first = 1 ] || echo "," >> results/idle_cpu.json; first=0
  echo "\"$arm\": {\"startup_s\": $(python3 -c "print(round($t1-$t0,2))"), \"idle\": $r}" >> results/idle_cpu.json
  $H stop $arm
done
echo "}" >> results/idle_cpu.json; cat results/idle_cpu.json; echo IDLE DONE
