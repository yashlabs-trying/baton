#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-phase7-baseline
export PATH=/home/yashs/goroot127/bin:/usr/bin:/bin
export GOCACHE=/home/yashs/gocache127
export GOMODCACHE=/mnt/c/Users/yashs/go/pkg/mod
export CGO_ENABLED=0
export GOPROXY=off
export GOSUMDB=off
cp go.mod /tmp/q2.mod
cp go.sum /tmp/q2.sum
go mod edit -modfile=/tmp/q2.mod -replace=golang.org/x/sys=/mnt/c/Users/yashs/go/pkg/mod/golang.org/x/sys@v0.47.0
export GOFLAGS='-modfile=/tmp/q2.mod -mod=mod'
go test ./internal/gateway/ -run '^$' -bench 'BenchmarkGateway(NoTools|Tools)$' -benchmem -count=5 > /mnt/c/Users/yashs/baton-qual3/reports/qualification3/evidence/bench_gateway_66.txt 2>&1
tail -14 /mnt/c/Users/yashs/baton-qual3/reports/qualification3/evidence/bench_gateway_66.txt
