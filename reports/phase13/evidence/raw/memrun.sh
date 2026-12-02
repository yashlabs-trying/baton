#!/bin/bash
# Fresh-process memory runs: every cell starts a new gateway so peak RSS is
# not inherited from earlier cells.
set -u
cd /home/claude/p13/harness
OUT=memory_results.jsonl; : > $OUT
run() { # name binary config size conc
  local name=$1 bin=$2 cfg=$3 size=$4 conc=$5
  setsid $bin -config $cfg > /dev/null 2>&1 &
  sleep 1.5
  local pid=$(pgrep -f "$bin -config $cfg" | head -1)
  local idle=$(grep VmRSS /proc/$pid/status | awk '{print $2}')
  /home/claude/p13/bin/loadharness -mode drive -cell-time 5s -min-requests 10 -sizes $size -conc $conc \
     -target $name=http://127.0.0.1:18097,pid=$pid -out /tmp/mem_cell.jsonl > /dev/null 2>&1
  python3 -c "
import json,sys
r=json.loads(open('/tmp/mem_cell.jsonl').readline()); r['idle_rss_kib_fresh_process']=$idle; r['config']='$cfg'
print(json.dumps(r))" >> $OUT
  kill $pid; sleep 1
}
for size in 1MiB 8MiB 32MiB; do for conc in 1 8; do
  run baton_prev /home/claude/p13/bin/baton-base baton-mem.yaml $size $conc
  run baton_p13_final /home/claude/p13/bin/baton-final baton-mem.yaml $size $conc
done; done
run baton_prev /home/claude/p13/bin/baton-base baton-mem.yaml 8MiB 64
run baton_p13_final /home/claude/p13/bin/baton-final baton-mem.yaml 8MiB 64
run baton_p13_final_budget256 /home/claude/p13/bin/baton-final baton-mem-budget.yaml 8MiB 64
echo MEMDONE
