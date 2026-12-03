#!/bin/bash
export PATH="$HOME/go-sdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
export GOCACHE="$HOME/.cache/go-build"
export GOFLAGS="${GOFLAGS:-}"
cd /mnt/c/Users/yashs/baton || exit 1
exec "$@"
