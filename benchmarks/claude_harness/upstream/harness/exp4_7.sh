#!/usr/bin/env bash
# Exp4 retry amplification, Exp5 cancellation, Exp6 overload, Exp7 long sessions + large bodies, SSRF, SDK repro
cd /home/claude/research; H=harness/svc.sh; B="python3 harness/bench.py"; PY=venv-litellm/bin/python
$H stopall >/dev/null 2>&1; sleep 1; $H start mock
taskset -c 1 harness/bin/mock -addr 127.0.0.1:9999 > logs/canary.log 2>&1 & echo $! > logs/canary.pid
mkdir -p results/exp4_retry results/exp5_cancel results/exp6_overload results/exp7_sessions results/security results/sdk
cancel_test() { arm=$1; port=$2
  curl -s -X POST localhost:9000/reset >/dev/null
  taskset -c 1 harness/bin/loadgen -url http://127.0.0.1:$port/v1/chat/completions -model cancel -stream -c 1 -n 20 -cancel-after 5 > results/exp5_cancel/${arm}_client.json
  sleep 6; curl -s localhost:9000/stats > results/exp5_cancel/${arm}_upstream.json; echo "$arm cancel: $(cat results/exp5_cancel/${arm}_upstream.json)"; }
for arm in goref litellm_litellm_B_minimal litellm_litellm_C_resilience rust; do
  port=4100; case $arm in litellm_*) port=4000;; rust) port=4200;; esac
  $H start $arm
  taskset -c 1 harness/bin/loadgen -url http://127.0.0.1:$port/v1/chat/completions -model ok -c 2 -d 3s >/dev/null
  taskset -c 1 $PY harness/ssrf_probe.py --port $port --arm $arm --out results/security/ssrf_$arm.json > /dev/null
  echo "$arm ssrf fails: $(grep -c FAIL results/security/ssrf_$arm.json)"
  if [ $arm != rust ]; then
    taskset -c 1 $PY harness/retry_amp.py --port $port --arm $arm --n 4 --out results/exp4_retry/$arm.json > results/exp4_retry/$arm.log 2>&1
    cancel_test $arm $port
  fi
  if [ $arm = goref ] || [ $arm = litellm_litellm_B_minimal ]; then
    for rate in 30 60 120 240; do
      $B --arm $arm --port $port --out results/exp6_overload/${arm}_rate${rate} -- -model okslow -rate $rate -d 30s -prompt 1024 -timeout 30s
    done
    $B --arm $arm --port $port --driver sessions --post-idle 30 --out results/exp7_sessions/${arm}_s20_t60 -- --sessions 20 --turns 60 --obs 4096 --model ok
    for kb in 1024 4096; do
      $B --arm $arm --port $port --post-idle 20 --out results/exp7_sessions/${arm}_body${kb}KB -- -model ok -c 4 -d 20s -prompt $((kb*1024)) -timeout 60s
    done
  fi
  $H stop $arm
done
$H start litellm_litellm_C2_capped; taskset -c 1 $PY harness/retry_amp.py --port 4000 --arm litellm_litellm_C2_capped --n 4 --models dead,e503,dead429 --out results/exp4_retry/litellm_litellm_C2_capped.json > results/exp4_retry/litellm_litellm_C2_capped.log 2>&1; $H stop litellm_litellm_C2_capped
taskset -c 1 $PY harness/repro_sdk_global_retries.py > results/sdk/global_num_retries.json 2> results/sdk/global_num_retries.err
kill $(cat logs/canary.pid)
echo EXP47 DONE
