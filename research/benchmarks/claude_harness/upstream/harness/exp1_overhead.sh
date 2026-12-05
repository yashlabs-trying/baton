#!/usr/bin/env bash
# Exp1: non-streaming gateway overhead. Each arm alone on CPU0; loadgen+mock on CPU1.
cd /home/claude/research; H=harness/svc.sh; B="python3 harness/bench.py"; O=results/exp1_overhead
$H stop goref; $H stop rust; $H stop litellm_litellm_B_minimal
run() { arm=$1; port=$2; path=$3; shift 3
  for c in 1 8; do for rep in 1 2 3; do
    $B --arm $arm --port $port --path $path --out $O/${arm}_c${c}_r${rep} -- -model ok -c $c -d 30s -warmup 5s -prompt 1024 "$@"
  done; done; }
run mock 9000 /m/ok/c32/v1/chat/completions
$H start goref; run goref 4100 /v1/chat/completions; $H stop goref
$H start rust; run rust 4200 /v1/chat/completions; $H stop rust
$H start litellm_litellm_B_minimal; run litellm_litellm_B_minimal 4000 /v1/chat/completions; $H stop litellm_litellm_B_minimal
