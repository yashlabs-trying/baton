# Repository audit — 0.3.0-rc.1

Branch `feature/final-release-candidate`; audited at the release commit
`cd5af0d` (see [FINAL_GO_NO_GO](FINAL_GO_NO_GO.md)). About 1,070 tracked
files, 25 MiB working tree, 34 MiB packed history.

## Layout after the launch work

| Path | Files | Purpose | Shipped in archives / image |
|---|---:|---|---|
| `cmd/`, `internal/` | 240 | product source | binaries |
| `configs/` | 6 | shipped configurations | yes |
| `profiles/` | 16 | model, backend, agent and policy profiles | yes |
| `examples/` | 29 | tested examples (quickstart, clients, agent loop, Docker, vLLM, configurations) | quickstart in archives; all in image |
| `docs/` | 54 | user documentation | no |
| `assets/` | 11 | brand SVGs, social preview, benchmark charts | no |
| `deploy/` | 2 | Docker Compose with vLLM | no |
| `scripts/` | 4 | `build_release.sh`, `release_gate.sh`, `smoke_quickstart.sh`, `verify.sh` | no |
| `.github/` | 9 | CI and release workflows, issue forms, PR template, release notes | no |
| `tests/` | 47 | fixtures, conformance, live-test inputs | no |
| `tools/` | 209 | verification harnesses (some imported by tests), historical phase tools | no |
| `benchmarks/` | 23 | BatonBench, mocks, differential harness, chart generator | no |
| `reports/` | 255 + launch | evidence for every published claim | no |
| `research/` | 139 | lab configs, phase scripts, notes, research harnesses (moved, not deleted) | no |
| root | 11 | README, LICENSE (Apache-2.0, unchanged), CHANGELOG, CONTRIBUTING, SECURITY, CODE_OF_CONDUCT, Makefile, Dockerfile, go.mod/sum, ignore files | LICENSE, README, CHANGELOG in archives |

## Clutter removed from the public surface (moved, nothing deleted)

| From | To |
|---|---|
| 18 lab and pod configs in `configs/` | `research/lab-configs/` |
| `configs/phase14-tool-catalog.example.yaml` | `configs/tool-catalog.example.yaml` |
| 6 phase scripts in `scripts/` | `research/scripts/` |
| `scripts/apex_final_verify.sh` | `scripts/release_gate.sh` |
| 5 phase benchmark harness directories in `benchmarks/` | `research/benchmarks/` |
| `docs/research/*` and the old WSL reproduction notes | `research/notes/` |
| 14 flat `docs/*.md` files | `docs/<section>/` |
| a stray compiled `gateway.test` binary | removed (build artifact) |

Every move is a `git mv`; `reports/README.md` maps old paths to new ones so
historical reports remain navigable. No report, raw data file, qualification
artifact or failed-experiment record was deleted or edited.

## Scans

| Check | Method | Result |
|---|---|---|
| Credentials | `git grep` over tracked files for API-key, token, private-key and cloud-credential patterns; `git log --all -S` for the Jupyter token seen in this project's chat and for private-key headers; file names (`.pem`, `.key`, `id_*`, `.env`) in all history | none found |
| Release artifacts | credential and private-path scan of the archives and binaries (see [artifact verification](ARTIFACT_VERIFICATION.md)) | clean |
| Private endpoints | IP-address scan outside `reports/` | one RunPod pod address and SSH port in `research/benchmarks/phase13_6/start_local.sh` → replaced by environment variables. **The address remains in earlier commits of the branch history.** It is a shared cloud host address, not a credential; the pod it belonged to should be stopped (see go/no-go) |
| Internal machine paths | `git grep` for home directories and Windows user paths | 2 files in `benchmarks/differential/` used a developer home path as a default → replaced by an environment variable. 91 historical scripts and configs under `research/` (57) and `tools/` (34) and one report still contain the developer's local paths (`/home/<user>`, `/mnt/c/Users/<user>`). They record how past runs were executed and contain no secrets; left unchanged and disclosed in `research/README.md` and `tools/README.md`. None is in a shipped artifact |
| `.sandbox-ca.crt` (sandbox proxy CA) | untracked, excluded via `.git/info/exclude` | not committed |
| Placeholders | `TODO`, `TBD`, `FIXME`, `XXX`, `lorem`, `<your…>`, `REPLACE` in public docs | none (`baton.example.com` in the reverse-proxy sample is an RFC 2606 example domain) |
| Marketing language | revolutionary, world's fastest, unbeatable, production-proven, blazing, game-changing, … | none |
| Filler phrasing | common AI-filler terms in public docs | none |
| Formatting | `gofmt -l` over all non-research Go files | clean |
| Module hygiene | `go mod verify`, `go mod tidy -diff` | clean |
| Dependency count | `go.mod` | one third-party module (`gopkg.in/yaml.v3`) |
| Vulnerabilities | `govulncheck` v1.10.0 | go1.24.13 build: 25 reachable stdlib vulnerabilities → toolchain moved to go1.26.11: **none** |
| License | `LICENSE` | Apache-2.0, unchanged |

## GitHub presentation (to apply at publication)

- Description: *A lightweight, agent-native AI inference gateway built for low
  overhead, reliable tool calling and efficient AI workloads.*
- Topics: `ai-gateway`, `llm`, `inference`, `ai-agents`, `golang`,
  `openai-compatible`, `vllm`, `tool-calling`, `developer-tools`,
  `infrastructure`, `high-performance`.
- Social preview: `assets/brand/social-preview.png` (1280×640; upload in
  repository settings — there is no API for it).
- Default branch: `main`, created from the release commit.
- Labels used by issue forms: `bug`, `enhancement` (GitHub defaults),
  `benchmark` (create).
- Private vulnerability reporting: enable (SECURITY.md relies on it).
- GHCR package `baton`: set visibility to public after the first push.

## Open items

- `go.mod` module path (`github.com/yashlabs-opensource/baton`) differs from
  the repository; `go install` does not work. Changing it touches every import
  and was left for after the release (roadmap).
- `tools/` mixes current verification harnesses with historical phase tools;
  they stay in place because reports reference their paths.
- `CODE_OF_CONDUCT.md` points conduct reports to the repository owner's GitHub
  profile; add a dedicated contact address if one exists.
