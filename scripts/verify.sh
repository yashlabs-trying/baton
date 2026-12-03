#!/usr/bin/env bash
# Full local verification gate. Usage: scripts/verify.sh [evidence-dir]
# Runs every step even if one fails and exits non-zero if any failed.
set -uo pipefail
EV="${1:-.verify}"
mkdir -p "$EV"
GO_BIN="${GO_BIN:-go}"
status=0
step() {
  local name="$1"; shift
  "$@" > "$EV/$name.log" 2>&1
  local rc=$?
  echo "$name exit=$rc" | tee -a "$EV/summary.txt"
  [ $rc -eq 0 ] || status=1
}
: > "$EV/summary.txt"
"$GO_BIN" version | tee -a "$EV/summary.txt"
git rev-parse HEAD 2>/dev/null | sed 's/^/commit=/' | tee -a "$EV/summary.txt"
step mod-verify "$GO_BIN" mod verify
step build "$GO_BIN" build ./...
step vet "$GO_BIN" vet ./...
step test "$GO_BIN" test -count=1 ./...
step race env CGO_ENABLED=1 "$GO_BIN" test -race -count=1 ./...
exit $status
