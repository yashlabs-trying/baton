#!/usr/bin/env bash
# Reproducible release archives. Run from the repository root.
#
#   scripts/build_release.sh                       # dist/, every target
#   VERSION=0.3.0-rc.1 OUT=/tmp/dist scripts/build_release.sh
#   TARGETS="linux/amd64" scripts/build_release.sh
#
# Produces, per target, baton_<version>_<os>_<arch>.tar.gz (.zip on Windows)
# containing baton, batonctl, LICENSE, README.md, CHANGELOG.md, configs/,
# profiles/ and examples/quickstart/, plus SHA256SUMS and BUILD_MANIFEST.txt.
# Archives are byte-reproducible: fixed file order, owners and timestamps
# (SOURCE_DATE_EPOCH, default: the commit time). Refuses a dirty tree
# (ALLOW_DIRTY=1 to override) so every archive maps to one commit.
set -euo pipefail

GO_BIN="${GO_BIN:-go}"
VERSION="${VERSION:-0.3.0-rc.1}"
OUT="${OUT:-dist}"
COMMIT="${COMMIT:-$(git rev-parse HEAD 2>/dev/null || echo unknown)}"
SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-$(git log -1 --format=%ct 2>/dev/null || echo 0)}"
export SOURCE_DATE_EPOCH
if [ "${ALLOW_DIRTY:-0}" != 1 ] && [ -n "$(git status --porcelain 2>/dev/null)" ]; then
  echo "refusing to build release from a dirty tree (ALLOW_DIRTY=1 to override)" >&2
  exit 1
fi
mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
BUILD_DATE="$(date -u -d "@$SOURCE_DATE_EPOCH" +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || echo unknown)"
LDFLAGS="-s -w -X github.com/yashlabs-opensource/baton/internal/version.Version=${VERSION} -X github.com/yashlabs-opensource/baton/internal/version.Commit=${COMMIT} -X github.com/yashlabs-opensource/baton/internal/version.BuildDate=${BUILD_DATE}"

# Public configuration shipped in every archive (lab configs stay in research/).
CONFIGS="configs/baton.yaml configs/baton.docker.yaml configs/sglang.yaml configs/llamacpp.yaml configs/providers.example.yaml configs/tool-catalog.example.yaml"

package() {
  local goos="$1" goarch="$2" ext="" name="baton_${VERSION}_${1}_${2}"
  [ "$goos" = windows ] && ext=".exe"
  local dir="$STAGE/$name"
  mkdir -p "$dir/configs" "$dir/examples"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" -o "$dir/baton$ext" ./cmd/gateway
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" -o "$dir/batonctl$ext" ./cmd/gatewayctl
  cp LICENSE README.md CHANGELOG.md "$dir/"
  cp $CONFIGS "$dir/configs/"
  cp -R profiles "$dir/profiles"
  cp -R examples/quickstart "$dir/examples/quickstart"
  find "$dir" -name '__pycache__' -prune -exec rm -rf {} +
  find "$dir" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
  if [ "$goos" = windows ]; then
    (cd "$STAGE" && python3 - "$name" "$OUT/$name.zip" <<'PY'
import os, sys, time, zipfile
src, dst = sys.argv[1], sys.argv[2]
dt = time.gmtime(max(int(os.environ["SOURCE_DATE_EPOCH"]), 315532800))[:6]
files = sorted(os.path.join(r, f) for r, _, fs in os.walk(src) for f in fs)
with zipfile.ZipFile(dst, "w", zipfile.ZIP_DEFLATED) as z:
    for p in files:
        zi = zipfile.ZipInfo(p, dt)
        zi.external_attr = (0o755 if os.access(p, os.X_OK) else 0o644) << 16
        zi.compress_type = zipfile.ZIP_DEFLATED
        with open(p, "rb") as f:
            z.writestr(zi, f.read())
PY
    )
  else
    (cd "$STAGE" && tar --sort=name --owner=0 --group=0 --numeric-owner --mtime="@$SOURCE_DATE_EPOCH" \
      --format=gnu -cf - "$name" | gzip -n -9 > "$OUT/$name.tar.gz")
  fi
}

for target in ${TARGETS:-linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64}; do
  package "${target%/*}" "${target#*/}"
done

(cd "$OUT" && sha256sum baton_"${VERSION}"_* > SHA256SUMS)
{
  echo "version=${VERSION}"
  echo "commit=${COMMIT}"
  echo "source_date_epoch=${SOURCE_DATE_EPOCH}"
  "$GO_BIN" version
} > "$OUT/BUILD_MANIFEST.txt"
cat "$OUT/SHA256SUMS"
