#!/bin/bash
export PATH="$HOME/go-sdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
export GOCACHE="$HOME/.cache/go-build"
cd /mnt/c/Users/yashs/baton || exit 1
go build -trimpath -ldflags "-s -w" -o /tmp/baton15 ./cmd/gateway
stat -c '%s' /tmp/baton15 > reports/phase15/binary_size_bytes.txt
BATON_TOKEN=testtoken /tmp/baton15 -config configs/llamacpp.yaml -addr 127.0.0.1:18080 > /tmp/baton15.log 2>&1 &
PID=$!
sleep 2
ps -o rss= -p $PID | tr -d ' ' > reports/phase15/idle_rss_kb.txt
kill $PID 2>/dev/null
cat reports/phase15/binary_size_bytes.txt reports/phase15/idle_rss_kb.txt
