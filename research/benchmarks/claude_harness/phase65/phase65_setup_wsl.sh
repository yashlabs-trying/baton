#!/usr/bin/env bash
# Phase 6.5: build the independent research harness (mock/loadgen/goref) in WSL.
set -euo pipefail
ROOT=${ROOT:-/home/yashs/baton65-research}
SRC=${SRC:-/mnt/c/Users/yashs/baton-research-round2/baton_litellm_round2}
GO_BIN=${GO_BIN:-/home/yashs/sdk/go/bin/go}
export GOPROXY=${GOPROXY:-off}
rm -rf "$ROOT"
mkdir -p "$ROOT"
cp -r "$SRC"/* "$ROOT"/
mkdir -p "$ROOT/harness/bin" "$ROOT/logs" "$ROOT/results/phase65"
(cd "$ROOT/harness/mock" && "$GO_BIN" build -o ../bin/mock .)
(cd "$ROOT/harness/loadgen" && "$GO_BIN" build -o ../bin/loadgen .)
(cd "$ROOT/harness/goref" && "$GO_BIN" build -o ../bin/goref .)
ls -l "$ROOT/harness/bin"
taskset -c 0 true && echo TASKSET_OK
