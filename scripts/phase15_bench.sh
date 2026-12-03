#!/bin/bash
export PATH="$HOME/go-sdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
export GOCACHE="$HOME/.cache/go-build"
cd /mnt/c/Users/yashs/baton || exit 1
mkdir -p reports/phase15
go test ./internal/gateway -run '^$' -bench 'BenchmarkGateway(NoTools|Tools)' -benchmem -benchtime 3s \
  -cpuprofile reports/phase15/gateway_cpu.prof -memprofile reports/phase15/gateway_mem.prof
go tool pprof -top -nodecount=25 reports/phase15/gateway_cpu.prof > reports/phase15/GATEWAY_CPU_TOP.txt 2>&1
go tool pprof -top -alloc_space -nodecount=25 reports/phase15/gateway_mem.prof > reports/phase15/GATEWAY_ALLOC_TOP.txt 2>&1
