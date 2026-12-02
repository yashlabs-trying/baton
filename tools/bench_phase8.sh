#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-phase8
export PATH=/home/yashs/goroot127/bin:/usr/bin:/bin
export GOCACHE=/home/yashs/gocache127 GOMODCACHE=/mnt/c/Users/yashs/go/pkg/mod
export CGO_ENABLED=0 GOPROXY=off GOSUMDB=off
cp go.mod /tmp/p8.mod; cp go.sum /tmp/p8.sum
go mod edit -modfile=/tmp/p8.mod -replace=golang.org/x/sys=/mnt/c/Users/yashs/go/pkg/mod/golang.org/x/sys@v0.47.0
export GOFLAGS='-modfile=/tmp/p8.mod -mod=mod'
go test ./internal/gateway/ -run '^$' -bench 'BenchmarkGateway(NoTools|Tools)$' -benchmem -count=3 > reports/phase8/evidence/bench_gateway.txt 2>&1
go test ./internal/compat/ -run '^$' -bench 'Benchmark(Prepare_OpenAI_Passthrough|Prepare_Translate_Gemini)' -benchmem -count=3 > reports/phase8/evidence/bench_compat.txt 2>&1
tail -10 reports/phase8/evidence/bench_gateway.txt
tail -10 reports/phase8/evidence/bench_compat.txt
