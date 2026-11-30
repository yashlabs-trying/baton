#!/bin/bash
export PATH="$HOME/go-sdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
export GOCACHE="$HOME/.cache/go-build"
cd /mnt/c/Users/yashs/baton || exit 1
go test ./... -count=1 > reports/phase15/go-test.txt 2>&1; echo test=$?
go vet ./... > reports/phase15/go-vet.txt 2>&1; echo vet=$?
go test -race ./internal/gateway ./internal/parser ./internal/reliability ./internal/schema ./internal/backend > reports/phase15/go-race.txt 2>&1; echo race=$?
