#!/usr/bin/env bash
cd /home/claude/research; H=harness/svc.sh; B="python3 harness/bench.py"
$H stopall >/dev/null 2>&1; sleep 1; $H start mock
for arm in goref litellm_litellm_B_minimal; do
  port=4100; [ $arm != goref ] && port=4000
  $H start $arm
  # warm
  taskset -c 1 harness/bin/loadgen -url http://127.0.0.1:$port/v1/chat/completions -model ok -stream -c 4 -d 5s >/dev/null
  for c in 1 32; do for rep in 1 2; do
    $B --arm $arm --port $port --out results/exp2_stream/${arm}_okslow_c${c}_r${rep} -- -model okslow -stream -c $c -d 30s -warmup 3s -prompt 1024
  done; done
  for u in nousage usage; do f=""; [ $u = usage ] && f="-usage"
    $B --arm $arm --port $port --out results/exp2_stream/${arm}_fast32chunks_c8_$u -- -model ok -stream $f -c 8 -d 20s -warmup 3s -prompt 1024
  done
  for c in 1 10 25 50 100 250 500; do
    $B --arm $arm --port $port --out results/exp3_sweep/${arm}_stream_c${c} -- -model okslow -stream -c $c -d 20s -warmup 5s -prompt 1024 -timeout 60s
  done
  $H stop $arm
done
for c in 1 100 500; do $B --arm mock --port 9000 --path /m/ok/c64/d15/t200/v1/chat/completions --out results/exp3_sweep/mock_stream_c${c} -- -model okslow -stream -c $c -d 20s -warmup 5s -prompt 1024; done
echo EXP23 DONE
