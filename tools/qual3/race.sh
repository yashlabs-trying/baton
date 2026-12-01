#!/usr/bin/env bash
set -uo pipefail
cd /mnt/c/Users/yashs/baton-qual3
export PATH=/home/yashs/goroot127/bin:/usr/bin:/bin
export GOCACHE=/home/yashs/gocache127
export GOMODCACHE=/mnt/c/Users/yashs/go/pkg/mod
export CGO_ENABLED=1
export GOFLAGS=-mod=mod
export GOPROXY=off
export GOSUMDB=off
log=reports/qualification3/evidence/race.log
cp go.mod /tmp/q3.go.mod.bak
cp go.sum /tmp/q3.go.sum.bak
# Local cache has x/sys v0.47.0 (requires Go >=1.25) but not v0.22.0. The
# substitution is build-environment only and is reverted immediately.
go mod edit -replace=golang.org/x/sys@v0.22.0=golang.org/x/sys@v0.47.0
{
  echo "go: $(go version)"
  echo "note: golang.org/x/sys v0.22.0 replaced by cached v0.47.0 for this race run only; go.mod restored after."
  echo "packages: internal/compat internal/backend internal/reliability internal/gateway internal/controlplane"
} > "$log"
go test -race -count=1 ./internal/compat/ ./internal/backend/ ./internal/reliability/ ./internal/gateway/ ./internal/controlplane/ >> "$log" 2>&1
rc=$?
cp /tmp/q3.go.mod.bak go.mod
cp /tmp/q3.go.sum.bak go.sum
echo "exit=$rc" >> "$log"
cat "$log"
exit $rc
