#!/bin/bash
export PATH="$HOME/go-sdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
export GOCACHE="$HOME/.cache/go-build"
cd /mnt/c/Users/yashs/baton || exit 1
set -x
go vet ./... > reports/phase1/go-vet.txt 2>&1
echo "vet_exit=$?"
go test ./... -count=1 > reports/phase1/go-test.txt 2>&1
echo "test_exit=$?"
go test -race ./internal/gateway ./internal/parser ./internal/reliability ./internal/schema ./internal/backend > reports/phase1/go-race.txt 2>&1
echo "race_exit=$?"
go test ./internal/parser -run '^$' -bench . -benchmem -count=1 > reports/phase1/parser-bench.txt 2>&1
echo "bench_exit=$?"
