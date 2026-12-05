# Installation

Baton is two static binaries: `baton` (the gateway) and `batonctl`
(configuration and template tools). They have no runtime dependencies. Baton
also needs its **model profiles** (`profiles/models/…`), which the release
archives and the container image include.

| Method | Platforms | Notes |
|---|---|---|
| [Release archive](#release-archives) | linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64 | recommended |
| [Container image](#docker) | linux/amd64, linux/arm64 | `ghcr.io/yashlabs-trying/baton` |
| [From source](#from-source) | anything Go supports | `make build` |

There are no Homebrew, apt, Scoop or other package-manager distributions.
`go install` is not supported (the Go module path differs from the repository
path); build from a clone instead.

## Release archives

Each archive is named `baton_<version>_<os>_<arch>.tar.gz` (`.zip` for
Windows) and unpacks to a directory of the same name:

```
baton_0.3.0-rc.1_linux_amd64/
  baton  batonctl  LICENSE  README.md  CHANGELOG.md
  configs/            baton.yaml, baton.docker.yaml, sglang.yaml, llamacpp.yaml,
                      providers.example.yaml, tool-catalog.example.yaml
  profiles/models/    shipped model profiles
  examples/quickstart/  baton.yaml, mock_upstream.py, README.md
```

### Linux and macOS

```bash
VERSION=0.3.0-rc.1
OS=linux            # or darwin
ARCH=amd64          # or arm64
BASE=https://github.com/yashlabs-trying/baton/releases/download/v$VERSION

curl -fsSLO "$BASE/baton_${VERSION}_${OS}_${ARCH}.tar.gz"
curl -fsSLO "$BASE/SHA256SUMS"

# verify: must print "<file>: OK"
grep " baton_${VERSION}_${OS}_${ARCH}.tar.gz\$" SHA256SUMS | sha256sum -c -      # Linux
grep " baton_${VERSION}_${OS}_${ARCH}.tar.gz\$" SHA256SUMS | shasum -a 256 -c -  # macOS

tar xzf "baton_${VERSION}_${OS}_${ARCH}.tar.gz"
cd "baton_${VERSION}_${OS}_${ARCH}"
./baton -version
```

On macOS the binaries are not notarized. If Gatekeeper blocks them after a
browser download, remove the quarantine attribute:
`xattr -d com.apple.quarantine baton batonctl`. Downloads made with `curl` are
not quarantined.

To put the binaries on your `PATH`, copy them (for example to
`/usr/local/bin`). Keep `configs/` and `profiles/` together in a directory you
start Baton from, or set absolute paths in the config (see
[Configuration paths](#configuration-paths)).

### Windows (PowerShell)

```powershell
$Version = "0.3.0-rc.1"
$Base = "https://github.com/yashlabs-trying/baton/releases/download/v$Version"
Invoke-WebRequest "$Base/baton_${Version}_windows_amd64.zip" -OutFile "baton_${Version}_windows_amd64.zip"
Invoke-WebRequest "$Base/SHA256SUMS" -OutFile SHA256SUMS

# verify: the two hashes must match
(Get-FileHash "baton_${Version}_windows_amd64.zip" -Algorithm SHA256).Hash.ToLower()
Select-String "baton_${Version}_windows_amd64.zip" SHA256SUMS

Expand-Archive "baton_${Version}_windows_amd64.zip" -DestinationPath .
cd "baton_${Version}_windows_amd64"
.\baton.exe -version
```

The Windows and macOS binaries are cross-compiled from the same source; the
test suite, live qualification and stress evidence all come from Linux. Treat
Windows and macOS as suitable for development until they have their own test
runs.

### Verifying a download

`SHA256SUMS` lists every archive. The release workflow checks two builds for
identical hashes. Rebuilding requires the same release tag context, Go
toolchain, file modes and archive-tool versions; pre-tag builds may have
different embedded module versions. See
[reproducibility](../benchmarks/reproducibility.md) and
`scripts/build_release.sh`. Verify downloads against the manifest attached
to that release.
`BUILD_MANIFEST.txt` in the release records the commit, Go version and build
time used.

## Docker

```bash
docker pull ghcr.io/yashlabs-trying/baton:0.3.0-rc.1
```

The image is distroless (`gcr.io/distroless/static-debian12:nonroot`), runs as
a non-root user, exposes port 8080 and starts
`baton -config /app/configs/baton.docker.yaml`. Mount your own config over
that path or pass `-config`. See [Docker and Compose](../deployment/docker.md).

If the image is not available in your environment, build it from a checkout:

```bash
git clone https://github.com/yashlabs-trying/baton && cd baton
docker build -t baton:local .
```

## From source

Requirements: Go 1.24 or newer (the module pins `toolchain go1.26.11`, which
the `go` command downloads automatically unless `GOTOOLCHAIN=local`), `make`,
git. CGO is not required.

```bash
git clone https://github.com/yashlabs-trying/baton
cd baton
make build                # → bin/baton, bin/batonctl
bin/baton -version
```

`make test` runs the unit tests and `make verify` runs the full local gate
(module verification, build, vet, tests, race detector). Release archives are
built with `make release` (`scripts/build_release.sh`); it refuses to build
from a dirty working tree.

## Configuration paths

Baton reads one YAML file (`-config`, default `configs/baton.yaml`). Inside
it, `server.profiles_dir` (default `profiles/models`) and any file paths are
resolved **relative to the current working directory**, not to the config
file. Start Baton from the archive or repository root, or use absolute paths.

## Upgrading

1. Read the [changelog](../../CHANGELOG.md) for behaviour changes. For
   `0.3.0-rc.1` in particular: invalid model tool calls are now delivered with
   diagnostic headers by default (set `reliability.invalid_output: reject` for
   the old blocking behaviour, now HTTP 422), deadlines return 504 and
   per-credential limits return 429.
2. Validate your existing config with the new binary before switching:
   `./batonctl configcheck -config /path/to/baton.yaml`.
3. Replace the binaries (and `profiles/`) and restart. On SIGTERM Baton stops
   accepting requests, reports not-ready on `/readyz`, and lets in-flight
   requests finish for up to `server.shutdown_timeout` (15 s by default).

## Uninstalling

Baton writes nothing outside the paths you configure. To remove it, delete the
binaries and the extracted directory. If you enabled `sessions.journal_path`,
delete that file as well. For a systemd install, also remove the unit file
(see [Linux service](../deployment/linux.md)). For Docker,
`docker rmi ghcr.io/yashlabs-trying/baton:0.3.0-rc.1`.
