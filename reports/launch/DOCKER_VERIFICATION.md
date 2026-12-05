# Docker verification — 0.3.0-rc.1

Release commit `cd5af0d`. Docker 29.9.3, linux/amd64. Raw output:
[`raw/docker/`](raw/docker/); script: [`raw/docker_verify.sh`](raw/docker_verify.sh).

## Build

| Build | Result |
|---|---|
| Unmodified `Dockerfile` | **not verifiable here**: the build stage's `apk add` fails with `TLS: server certificate not trusted` because this environment intercepts TLS (`raw/docker/build_unmodified_tail.txt`). This is an environment limit, not a Dockerfile defect, but it means the committed file has not been built end to end by this verification. |
| Committed `Dockerfile` + 2 lines that trust the sandbox CA, applied by `sed` at build time (`raw/docker/dockerfile.diff`: exactly 2 added lines, nothing else) | builds; image `27.7 MB`, user `nonroot:nonroot`, port 8080, entrypoint `baton -config /app/configs/baton.docker.yaml` |
| Base images | `golang:1.26.11-alpine` (build), `gcr.io/distroless/static-debian12:nonroot` (runtime) |

The unmodified Dockerfile is built by CI (`docker` job) on every change and by
the release workflow for linux/amd64 and linux/arm64. **Publication step 1
in the [release checklist](FINAL_RELEASE_CHECKLIST.md) requires that CI build
to pass before tagging.**

## Container behaviour

| Check | Result |
|---|---|
| `baton -version` in the image | `baton 0.3.0-rc.1 (cd5af0d, unknown, go1.26.11)` (build date is not passed to `docker build`) |
| `batonctl version` | `batonctl 0.3.0-rc.1 (cd5af0d, …)` — fixed in this release; previously printed `dev` |
| `batonctl configcheck` on the image's default config | valid |
| README quick start against the container (mounted `examples/quickstart/baton.yaml`, host network): plain, stream, tool call, streamed tool call, invalid call delivered and flagged, 401, unknown model, readiness, metrics, model list, upstream down → 502 `not_dispatched`, readiness 503 | 12/12 pass |
| `docker stop` with a 20 s grace period | exit code 0 after 69 ms |
| Client token in container logs | absent |
| `examples/docker` Compose (mock upstream in `python:3.12-alpine` + Baton image): `up`, `examples/curl/requests.sh` (health, models, chat, stream, tool call, 401), `down` | all pass |
| `docker compose config` for `deploy/docker-compose.yaml` (with and without `--profile gpu`) and `examples/docker/docker-compose.yaml` | valid |

## Not verified

- The GPU Compose profile (`vllm/vllm-openai:v0.34.0` + Baton) was not run (no
  GPU in this environment). The image tag was confirmed to exist.
- The linux/arm64 image is built only by the release workflow (QEMU); it was
  not built or run here.
- `ghcr.io/yashlabs-trying/baton` does not exist until the release workflow
  pushes it; the docs explain how to build locally in the meantime.
