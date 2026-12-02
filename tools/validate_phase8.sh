#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-phase8
export PATH=/home/yashs/goroot127/bin:/usr/bin:/bin
export GOCACHE=/home/yashs/gocache127 GOMODCACHE=/mnt/c/Users/yashs/go/pkg/mod
export CGO_ENABLED=0 GOPROXY=off GOSUMDB=off
cp go.mod /tmp/p8.mod; cp go.sum /tmp/p8.sum
go mod edit -modfile=/tmp/p8.mod -replace=golang.org/x/sys=/mnt/c/Users/yashs/go/pkg/mod/golang.org/x/sys@v0.47.0
export GOFLAGS='-modfile=/tmp/p8.mod -mod=mod'
go vet ./... > reports/phase8/evidence/vet.log 2>&1
go test -count=1 ./... > reports/phase8/evidence/test_all.log 2>&1
echo test_exit=$?
tail -3 reports/phase8/evidence/test_all.log
go build -o /tmp/baton_p8 ./cmd/gateway
ls -l /tmp/baton_p8
