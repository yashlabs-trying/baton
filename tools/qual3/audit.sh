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
{
  echo "go: $(go version)"
  echo "module deps: $(go list -m all | wc -l)"
  echo "package deps(cmd/gateway): $(go list -deps ./cmd/gateway | wc -l)"
  echo "third-party modules:"
  go list -m all | grep -v '^github.com/yashlabs-opensource/baton' | grep ' ' || true
} > reports/qualification3/evidence/deps.txt
go vet ./... > reports/qualification3/evidence/vet.log 2>&1
go test -count=1 ./... > reports/qualification3/evidence/test_all.log 2>&1
echo "exit=$?" >> reports/qualification3/evidence/test_all.log
tail -4 reports/qualification3/evidence/test_all.log
