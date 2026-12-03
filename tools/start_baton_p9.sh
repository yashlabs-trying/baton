#!/usr/bin/env bash
set -euo pipefail
cd /mnt/c/Users/yashs/baton-qual4
export PATH=/home/yashs/goroot127/bin:/usr/bin:/bin
export GOCACHE=/home/yashs/gocache127 GOMODCACHE=/mnt/c/Users/yashs/go/pkg/mod
export CGO_ENABLED=0 GOPROXY=off GOSUMDB=off
cp go.mod /tmp/q4.mod; cp go.sum /tmp/q4.sum
go mod edit -modfile=/tmp/q4.mod -replace=golang.org/x/sys=/mnt/c/Users/yashs/go/pkg/mod/golang.org/x/sys@v0.47.0
GOFLAGS='-modfile=/tmp/q4.mod -mod=mod' go build -o /home/yashs/q3bin/baton_p8 ./cmd/gateway
export AICREDITS_API_KEY=$(sed -n 's/^AICREDITS_API_KEY=//p' /mnt/c/Users/yashs/AppData/Local/Temp/opencode/live_round1.env | tr -d '\r')
setsid /home/yashs/q3bin/baton_p8 -config reports/phase9/configs/baton_phase8.yaml >/tmp/baton_p9.log 2>&1 < /dev/null &
sleep 2
curl -s -o /dev/null -w 'baton=%{http_code}\n' http://127.0.0.1:8123/healthz || true
