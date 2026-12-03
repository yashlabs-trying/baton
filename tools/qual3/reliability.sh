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
out=reports/qualification3/evidence/reliability_security.log
: > "$out"
echo "packages: gateway protocol reliability security backend compat" >> "$out"
go test -count=1 -v ./internal/gateway/ ./internal/protocol/ ./internal/reliability/ ./internal/security/ ./internal/backend/ ./internal/compat/ >> "$out" 2>&1
echo "exit=$?" >> "$out"
python3 - "$out" <<'PY'
import re,sys,collections
c=collections.Counter()
for line in open(sys.argv[1],encoding='utf-8'):
    m=re.match(r'^--- (PASS|FAIL|SKIP): (\S+)',line)
    if m: c[m.group(1)]+=1
print(dict(c))
PY
grep -c '^--- PASS' "$out"
grep -c '^--- FAIL' "$out" || true
