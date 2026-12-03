#!/usr/bin/env bash
# Reproducible stripped release binaries. Run from the repository root.
# Refuses a dirty tree (set ALLOW_DIRTY=1 to override) so every binary maps to
# one commit; writes SHA256SUMS and a build manifest next to the binaries.
set -euo pipefail

GO_BIN="${GO_BIN:-go}"
VERSION="${VERSION:-0.2.0-apex-final}"
OUT="${OUT:-dist}"
if [ -z "${COMMIT:-}" ]; then
  COMMIT="$(git rev-parse HEAD 2>/dev/null || echo unknown)"
fi
if [ "${ALLOW_DIRTY:-0}" != 1 ] && [ -n "$(git status --porcelain 2>/dev/null)" ]; then
  echo "refusing to build release from a dirty tree (ALLOW_DIRTY=1 to override)" >&2
  exit 1
fi
mkdir -p "$OUT"
LDFLAGS="-s -w -X github.com/yashlabs-opensource/baton/internal/version.Version=${VERSION} -X github.com/yashlabs-opensource/baton/internal/version.Commit=${COMMIT}"

build() {
  local goos="$1" goarch="$2" suffix="$3"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" \
    -o "$OUT/baton-${goos}-${goarch}${suffix}" ./cmd/gateway
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" \
    -o "$OUT/batonctl-${goos}-${goarch}${suffix}" ./cmd/gatewayctl
}

for target in ${TARGETS:-linux/amd64 linux/arm64 darwin/arm64 windows/amd64}; do
  goos="${target%/*}"; goarch="${target#*/}"; suffix=""
  [ "$goos" = windows ] && suffix=".exe"
  build "$goos" "$goarch" "$suffix"
done

(cd "$OUT" && sha256sum baton-* batonctl-* > SHA256SUMS)
{
  echo "version=${VERSION}"
  echo "commit=${COMMIT}"
  "$GO_BIN" version
  for f in "$OUT"/baton-* "$OUT"/batonctl-*; do "$GO_BIN" version -m "$f"; done
} > "$OUT/BUILD_MANIFEST.txt"
ls -l "$OUT"
