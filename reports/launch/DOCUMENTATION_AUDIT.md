# Documentation audit — 0.3.0-rc.1

Scope: `README.md`, `docs/` (48 pages plus 6 decision records), `examples/` (11 READMEs), root
community files, issue and PR templates, launch drafts.

## Structure delivered

| Brief section | Delivered |
|---|---|
| README A–M | header (SVG) and six badges backed by real infrastructure (release, CI, license, Go, platforms, container); what Baton is; why it was built; Mermaid architecture separating stable path from opt-in features; feature matrix in four tiers (qualified / optional / experimental / not supported); performance in four separated kinds with hardware, versions, concurrency, sample sizes and limits; quick start; install for all platforms with checksums; integrations with tested/untested status; configuration; security and reliability; status and roadmap without dates; community |
| §5 docs tree | `getting-started/` (installation, quickstart, first-deployment) · `configuration/` (reference with every key and default, upstreams, authentication, environment variables) · `architecture/` (overview, request lifecycle, deep dive, agent optimizations, existing specs, ADRs) · `integrations/` (clients, vLLM, SGLang, llama.cpp, agent frameworks, hosted providers) · `deployment/` (Docker, Linux/systemd, reverse proxy, production checklist, operations) · `benchmarks/` (landing, methodology, live, gateway-only, agent correctness, stress and regression, reproducibility) · `reference/` (API, error codes and headers, metrics, CLI, experimental features, model profiles, protocol compatibility, dependencies) · `security.md`, `troubleshooting.md`, `faq.md`, `roadmap.md`, `known-limitations.md` |
| §6 deep dive | `docs/architecture/deep-dive.md`: admission order, single-pass decode, schema cache, raw-body forwarding and alias splice, transport dispatch tracking, streaming transaction, memory bounds, concurrency and shutdown, stable vs experimental entry points — each with file and function references |
| §7 examples | quickstart, curl, python, javascript, go, agent-tool-calling, docker, vllm, configurations (production, multi-tenant, reject, custom model), opencode |
| §8 benchmarks | landing page with six generated SVG charts (`benchmarks/charts/make_charts.py` from raw data), per-kind pages, methodology, reproducibility; Bifrost's better rows published |
| §12 experimental | `docs/reference/experimental-features.md`: tool selection, escape repair, MASI, hosted-provider engine, connection replay — each with config, evidence and limits; cache isolation documented as optional |

## How the content was verified

- **Commands.** The quick start is executed end to end by
  `scripts/smoke_quickstart.sh` (16 checks: normal request, stream, tool
  call, streamed tool call, invalid call delivered and flagged, 401, unknown
  model, readiness, metrics, model list, upstream down with dispatch header,
  readiness 503, clean SIGTERM stop, token absent from log, both failure log
  records) against the source build, the extracted release archive and the
  container image. Example programs were run against the mock
  ([installation verification](INSTALLATION_VERIFICATION.md)).
- **Outputs.** Every response body, header and log line quoted in the docs was
  captured from the `0.3.0-rc.1` binary, not written from memory.
- **Configuration.** The full-defaults listing is generated from
  `controlplane.Default()`; every shipped and example config passes
  `batonctl configcheck`; startup error messages in troubleshooting were
  reproduced.
- **Flags and CLI.** `baton -h`, every `batonctl` subcommand's `-h`, and their
  behaviour (exit codes, output shape) were checked.
- **Error codes, headers, metrics.** Taken from the source (`grep` of
  `StreamError` codes, `X-Baton-*` headers, metric names and labels) and
  checked against a live `/metrics` scrape.
- **Links.** A link checker over all public Markdown (relative paths and
  heading anchors, GitHub slug rules): 0 broken links.
- **Claims.** See [claims audit](CLAIMS_AUDIT.md).

## Defects found and fixed

| # | Defect | Fix |
|---|---|---|
| 1 | Release archives did not include `profiles/`; Baton cannot start without them | packaging fixed (`build_release.sh`); CI checks archive contents |
| 2 | Config paths are relative to the working directory, not the config file | documented in installation, quickstart, Docker, systemd and troubleshooting |
| 3 | `go install` cannot work (module path ≠ repository path) | documented; roadmap item |
| 4 | Old docs described 502 for invalid model output, 503 for tenant limits, "Docker not run", Phase labels, WSL toolchains | `streaming.md`, `operations.md`, `overview.md`, `threat-model.md`, `agent-ir.md`, `model-profiles.md`, `protocol-compatibility.md`, `dependencies.md`, `schema-intelligence.md`, `known-limitations.md` updated |
| 5 | `examples/curl/README` claim that the script prints headers | corrected in first-deployment doc |
| 6 | `/metrics`, `/healthz`, `/readyz`, `/v1/models` are unauthenticated — previously undocumented | documented in API, authentication, security, production checklist |
| 7 | `batonctl configcheck` passes when a token variable is unset (it does not read the environment) while `baton` refuses to start | documented in environment variables and CLI reference |
| 8 | No access log for successful requests | documented (metrics, proxy access log, `transport_trace`) |
| 9 | Release gate default baseline (`baton-apex-rc1` tag) did not exist | default set to `4433b7e`; header updated |
| 10 | Live keep-alive result overstated in a first draft | corrected (claims audit) |
| 11 | `scripts/apex_final_verify.sh` references after the rename | updated; old paths mapped in `reports/README.md` |
| 12 | Go 1.24 toolchain out of support with reachable stdlib vulnerabilities | toolchain go1.26.11; docs updated |
| 13 | Docs said logs go to standard error; they go to standard output (found by the onboarding test) | metrics reference and production checklist corrected |
| 14 | `batonctl version` in the container printed `dev` | Dockerfile stamps `batonctl` |

## Known documentation gaps

- macOS and Windows install steps are written from the platform tools'
  documented behaviour; the binaries were not run on those systems.
- systemd unit, reverse-proxy snippets and the Kubernetes notes are starting
  points; they were not executed in this verification.
- SGLang and llama.cpp guides describe adapters tested against mocks/CPU.
