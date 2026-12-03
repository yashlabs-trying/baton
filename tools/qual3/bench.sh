#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual3
export PATH=/home/yashs/goroot127/bin:/usr/bin:/bin
export GOCACHE=/home/yashs/gocache127
export GOMODCACHE=/mnt/c/Users/yashs/go/pkg/mod
export CGO_ENABLED=0
export GOPROXY=off
export GOSUMDB=off
cp go.mod /tmp/q3.mod
cp go.sum /tmp/q3.sum
go mod edit -modfile=/tmp/q3.mod -replace=golang.org/x/sys=/mnt/c/Users/yashs/go/pkg/mod/golang.org/x/sys@v0.47.0
export GOFLAGS='-modfile=/tmp/q3.mod -mod=mod'
go test ./internal/compat/ -run '^$' -bench 'Benchmark(Prepare_OpenAI_Passthrough|Prepare_Groq_Splice|Prepare_UntrustedValidation|FullDecodeReencode|Resolve|E2E)$' -benchmem -count=3 > reports/qualification3/evidence/bench_compat.txt 2>&1
go test ./internal/gateway/ -run '^$' -bench 'BenchmarkGateway(NoTools|Tools)$' -benchmem -count=3 > reports/qualification3/evidence/bench_gateway.txt 2>&1
go test ./internal/reliability/ -run '^$' -bench . -benchmem -count=3 > reports/qualification3/evidence/bench_reliability.txt 2>&1
go test ./internal/storage/ -run '^$' -bench . -benchmem -count=3 > reports/qualification3/evidence/bench_storage.txt 2>&1
tail -4 reports/qualification3/evidence/bench_compat.txt
tail -4 reports/qualification3/evidence/bench_gateway.txt
