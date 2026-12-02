#!/bin/bash
# Interleaved baseline/head gateway benchmarks. Usage: runbench.sh ROUNDS OUT
. /home/claude/gomod/env.sh
ROUNDS=$1; OUT=$2; : > $OUT
PAT='P11_AgentLong_Context|MASI_A_Disabled|MASI_D_Applied|GatewayNoTools|GatewayTools'
for r in $(seq 1 $ROUNDS); do
  for tree in base head; do
    dir=/home/claude/bench/base; [ $tree = head ] && dir=/home/claude/src
    (cd $dir && go test ./internal/gateway -run xxx -bench "$PAT" -benchtime 500x -benchmem -count 1 2>&1 | grep '^Benchmark' | sed "s/^/$tree $r /") >> $OUT
  done
done
