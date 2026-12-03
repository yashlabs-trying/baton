#!/usr/bin/env bash
# Reproducible stripped binaries. Run from the repository root.
set -euo pipefail

GO_BIN="${GO_BIN:-go}"
VERSION="${VERSION:-0.1.0-phase2-6}"
COMMIT="${COMMIT:-unknown}"
OUT="${OUT:-dist}"
mkdir -p "$OUT"

build() {
  local goos="$1" goarch="$2" suffix="$3"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" "$GO_BIN" build -trimpath \
    -ldflags "-s -w -X github.com/yashlabs-opensource/baton/internal/version.Version=${VERSION} -X github.com/yashlabs-opensource/baton/internal/version.Commit=${COMMIT}" \
    -o "$OUT/baton-${goos}-${goarch}${suffix}" ./cmd/gateway
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" "$GO_BIN" build -trimpath \
    -ldflags "-s -w -X github.com/yashlabs-opensource/baton/internal/version.Version=${VERSION} -X github.com/yashlabs-opensource/baton/internal/version.Commit=${COMMIT}" \
    -o "$OUT/batonctl-${goos}-${goarch}${suffix}" ./cmd/gatewayctl
}

build linux amd64 ""
build linux arm64 ""
ls -l "$OUT"
