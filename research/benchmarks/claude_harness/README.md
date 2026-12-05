# Claude round-2 harness (vendored, adapted)

Source: `baton_litellm_round2.zip` (independent audit of LiteLLM v1.111.1).
This copy is preserved for reproducibility and for the Phase 6.5 Baton measurements.
The Go reference proxy (`upstream/harness/goref`) is **not Baton**.

## Layout

- `upstream/harness/` — mock backend, loadgen, goref, bench/functional/retry scripts,
  sessions simulator (Go/Python, unmodified).
- `upstream/configs/` — LiteLLM minimal/resilience, Rust gateway, goref routes.
- `phase65/` — Phase 6.5 adapters that add actual Baton arms, generate per-mode
  configs, and write comparative results.

## Running

The scripts default to `/home/yashs/baton65-research` (WSL). Override with
`BATON65_ROOT`. Build the harness binaries first:

```bash
cd /home/yashs/baton65-research
(cd harness/mock && go build -o ../bin/mock .)
(cd harness/loadgen && go build -o ../bin/loadgen .)
(cd harness/goref && go build -o ../bin/goref .)
```

Build Baton: `go build -o harness/bin/baton ./cmd/gateway`.

LiteLLM is installed in an isolated virtualenv from PyPI release 1.111.1. The
wheel SHA-256 is recorded in `reports/phase65/raw/ENVIRONMENT.md`; the upstream
source commit could not be verified because GitHub is unreachable from this host.

## Attribution

The upstream harness and LiteLLM comparison method are from the round-2 research
package. The Phase 6.5 scripts add Baton as arms E/F and per-mode backend configs.
