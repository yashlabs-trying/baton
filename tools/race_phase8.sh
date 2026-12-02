#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-phase8
export PATH=/home/yashs/goroot127/bin:/usr/bin:/bin
export GOCACHE=/home/yashs/gocache127 GOMODCACHE=/mnt/c/Users/yashs/go/pkg/mod
export CGO_ENABLED=1 GOPROXY=off GOSUMDB=off
cp go.mod /tmp/p8.mod; cp go.sum /tmp/p8.sum
go mod edit -modfile=/tmp/p8.mod -replace=golang.org/x/sys=/mnt/c/Users/yashs/go/pkg/mod/golang.org/x/sys@v0.47.0
export GOFLAGS='-modfile=/tmp/p8.mod -mod=mod'
go test -race -count=1 ./internal/compat/ ./internal/protocol/ ./internal/controlplane/ ./internal/reliability/ ./internal/gateway/ > reports/phase8/evidence/race.log 2>&1
echo race_exit=$?
tail -10 reports/phase8/evidence/race.log
