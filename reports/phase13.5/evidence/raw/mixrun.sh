#!/bin/bash
# Mixed-workload fairness: fresh gateway per configuration, slow mock upstream.
set -u
cd /home/claude/p13/harness
pkill -f 'loadharness -mode mock'; sleep 1
setsid /home/claude/p13/bin/loadharness -mode mock -addr 127.0.0.1:18000 -delay 200ms > mock_mix.log 2>&1 &
sleep 1
MIX="chat:1KiB:16,stream:10KiB:8:stream,agent:1MiB:16,large:8MiB:48"
: > mix_results.jsonl
for spec in "p13_none:baton-head:mix-none.yaml" "p13_body_budget_256MiB:baton-head:mix-body256.yaml" "p135_admission_disabled:baton-p135:mix-none.yaml" "p135_memory_admission_1GiB:baton-p135:mix-memadmit.yaml"; do
  IFS=: read name bin cfg <<< "$spec"
  setsid /home/claude/p13/bin/$bin -config $cfg > /dev/null 2>&1 &
  sleep 1.5
  pid=$(pgrep -f "$bin -config $cfg" | head -1)
  /home/claude/p13/bin/loadharness -mode mixed -mix "$MIX" -duration 15s -target $name=http://127.0.0.1:18097,pid=$pid -out /tmp/mix_cell.jsonl 2>&1 | sed "s/^/[$name] /"
  cat /tmp/mix_cell.jsonl >> mix_results.jsonl
  kill $pid; sleep 1
done
pkill -f 'loadharness -mode mock'
echo MIXDONE
