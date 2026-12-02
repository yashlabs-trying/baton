#!/bin/bash
# Per-commit ablation: identical benchmark code and payload at every commit.
set -u
. /home/claude/p13/env.sh
cd /home/claude/p13/src
OUT=/home/claude/p13/ablation/results
mkdir -p $OUT
for c in 5e36c6a 516a4b5 6cf88b7 69f1b0d e4e30df 9c4fc0b f21404e c77cd3d b6e4ffe f42ecd5 c2d46e0; do
  wt=/home/claude/p13/ablation/wt_$c
  rm -rf $wt; git worktree add -q -f $wt $c 2>/dev/null
  rm -f $wt/internal/gateway/phase13_payload_test.go $wt/internal/gateway/phase13_stage_bench_test.go
  cp /home/claude/p13/ablation/payload_standalone_test.go $wt/internal/gateway/zz_p13_payload_test.go
  cp /home/claude/p13/ablation/stage_bench_test.go.in $wt/internal/gateway/zz_p13_stage_bench_test.go
  (cd $wt && go test ./internal/gateway -run XXX -bench 'BenchmarkP13Handler/(1KiB|100KiB|1MiB|8MiB)/nostore' -benchmem -count=4 -timeout 0 > $OUT/$c.txt 2>&1)
  echo "$c $(grep -c ns/op $OUT/$c.txt) lines"
  git worktree remove --force $wt
done
echo ALLDONE
