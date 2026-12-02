#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual3
export PATH=/home/yashs/goroot127/bin:/usr/bin:/bin
export GOCACHE=/home/yashs/gocache127
export GOMODCACHE=/mnt/c/Users/yashs/go/pkg/mod
export CGO_ENABLED=0
export GOFLAGS=-mod=mod
export GOPROXY=off
export GOSUMDB=off
out=reports/qualification3/evidence/fuzz_run.log
: > "$out"
for t in FuzzScannerSafety FuzzPrepareSafety FuzzDecodeSafety; do
  echo "=== $t ===" | tee -a "$out"
  go test ./internal/compat/ -run '^$' -fuzz="$t" -fuzztime=20s 2>&1 | tail -8 | tee -a "$out"
done
