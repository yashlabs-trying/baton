# 06 — Production release and qualification readiness

## Identity

- Starting point: `baton-apex-rc1` = commit `935639e157b699c779cab4c385893632ea3bc0fd`,
  tree `adfd8ba6b3adf1fba94e55c452083430e879c200` (verified: package SHA256SUMS OK,
  source zip identical to the bundle tree).
- Phase 14 ancestry (`e94b8e2`): **unrecoverable here**. The original Phase 14 git
  history was not provided, and it is not manufactured. If you have the Phase 14
  bundle, compare its tree to the `light-baseline` tag; the only intended differences
  are the archived history paths listed in Apex `HISTORY_SHA256SUMS`.
- Candidate: tag `baton-apex-final-candidate` on `release/apex-engineering-final`.
  Version string `0.2.0-apex-final`.

## Release procedure (your machine)

```bash
git clone -b release/apex-engineering-final baton-apex-final.bundle baton && cd baton
SOAK=1 scripts/apex_final_verify.sh            # evidence in ../apex-final-evidence
cat ../apex-final-evidence/summary.txt          # expect overall=PASS
git tag -a baton-apex-engineering-final -m "verified by apex_final_verify.sh"
```

The script's `release_build` step refuses a dirty tree. It builds linux/amd64,
linux/arm64, darwin/arm64 and windows/amd64, and writes `SHA256SUMS` and
`BUILD_MANIFEST.txt`. Only linux/amd64 is runtime-tested (by the smoke and soak steps);
the others are cross-compiled only. The container is built from the repo Dockerfile
(distroless static, nonroot, `-s -w`), tested, and saved as
`baton-apex-final-image.tar.gz`.

**Not done here:** release binaries, container image, SBOM, vulnerability scan
(govulncheck needs the network) and license inventory. With one dependency, the
license inventory is `gopkg.in/yaml.v3` (MIT and Apache-2.0) plus the Go standard
library (BSD-3-Clause).

## Quickstart (to be confirmed by the script's container step)

1. Write a config with `backend.base_url` pointing at your vLLM server.
2. Put the token in an env var, referenced via `auth.tokens[].token_env`.
3. Start with `baton -config cfg.yaml`.
4. Point an OpenAI client at `http://host:8080/v1` with `Authorization: Bearer <token>`.
5. Optionally enable `tool_catalog.mode: experimental` or
   `generation.response_format_validation: enforce`. Watch the `X-Baton-Tool-Catalog-*`
   and `X-Baton-Response-Validation` headers.
6. Stop with SIGTERM (graceful).

`configs/baton.yaml` documents every new field.

## Live qualification

Deferred by design. Harness (`tools/apex/qualsmoke`, `seldiff`, `loadgen`), plan and
budget are unchanged from Apex report 08 (about 11M prompt tokens, about 6–10 GPU
hours). The sealed holdout was not opened.

**Experimental until live evidence:** the tool-catalog shortlist, quality of
structured-output enforcement, and MASI.
