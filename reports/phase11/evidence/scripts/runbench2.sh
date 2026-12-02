#!/bin/bash
. /home/claude/gomod/env.sh
ROUNDS=$1; OUT=$2; PAT=$3; N=$4; : > $OUT
for r in $(seq 1 $ROUNDS); do
  for tree in base head; do
    dir=/home/claude/bench/base; [ $tree = head ] && dir=/home/claude/src
    (cd $dir && go test ./internal/gateway -run xxx -bench "$PAT" -benchtime ${N}x -benchmem -count 1 2>&1 | grep '^Benchmark' | sed "s/^/$tree $r /") >> $OUT
  done
done
