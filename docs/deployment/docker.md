# Docker and Compose

## The image

| Property | Value |
|---|---|
| Image | `ghcr.io/yashlabs-trying/baton:<version>` (published with each release), or build locally |
| Platforms | linux/amd64, linux/arm64 |
| Base | `gcr.io/distroless/static-debian12:nonroot` — no shell, no package manager |
| User | `nonroot` (UID 65532) |
| Port | 8080 |
| Entrypoint | `/usr/local/bin/baton -config /app/configs/baton.docker.yaml` |
| Contents | `/usr/local/bin/baton`, `/usr/local/bin/batonctl`, `/app/configs`, `/app/profiles`, `/app/examples`, `/app/data` (writable, for an optional session journal) |

Build it from a checkout (the [Dockerfile](../../Dockerfile) is a two-stage
build: `golang:1.26.11-alpine`, then distroless):

```bash
docker build -t baton:local \
  --build-arg VERSION=0.3.0-rc.1 --build-arg COMMIT=$(git rev-parse --short HEAD) .
```

## Run it

The default config `/app/configs/baton.docker.yaml` expects a vLLM server at
`http://vllm:8000` serving `qwen2.5-0.5b-instruct` and reads the client token
from `BATON_TOKEN`. For your own setup, mount a config:

```bash
docker run -d --name baton -p 8080:8080 \
  -e BATON_TOKEN="$(openssl rand -hex 32)" \
  -v "$PWD/baton.yaml:/app/configs/baton.yaml:ro" \
  ghcr.io/yashlabs-trying/baton:0.3.0-rc.1 -config /app/configs/baton.yaml
```

Inside the container, `server.addr` must listen on all interfaces (`":8080"`),
`server.profiles_dir` should be `/app/profiles/models`, and
`backend.base_url` must be reachable from the container's network (not
`127.0.0.1`, which is the container itself). Validate a config with the same
image:

```bash
docker run --rm -v "$PWD/baton.yaml:/c.yaml:ro" --entrypoint /usr/local/bin/batonctl \
  ghcr.io/yashlabs-trying/baton:0.3.0-rc.1 configcheck -config /c.yaml
```

There is no shell or `curl` in the image, so container health checks must
come from outside (a Compose/Kubernetes HTTP probe on `/healthz` and `/readyz`).

## Compose: Baton with a mock upstream (no GPU)

[examples/docker](../../examples/docker/) runs Baton in front of the
quick-start mock:

```bash
cd examples/docker
export BATON_TOKEN=dev-token
docker compose up --build -d
BATON_TOKEN=dev-token bash ../curl/requests.sh
docker compose down
```

## Compose: Baton with vLLM on one GPU

[deploy/docker-compose.yaml](../../deploy/docker-compose.yaml) starts vLLM
(`vllm/vllm-openai:v0.34.0`, the version Baton was qualified on) and Baton.
It needs the NVIDIA container toolkit.

```bash
cd deploy
export BATON_TOKEN="$(openssl rand -hex 32)"
docker compose --profile gpu up --build -d
docker compose logs -f gateway
```

Without `--profile gpu` only Baton starts; point `backend.base_url` in the
config at an existing server. vLLM's port is published on `127.0.0.1` only.
This Compose file was validated with `docker compose config`; the GPU profile
was not run for this release.

## Kubernetes notes

There are no Helm charts or manifests yet. If you deploy on Kubernetes:

- liveness probe: `GET /healthz`; readiness probe: `GET /readyz`;
- `terminationGracePeriodSeconds` larger than `server.shutdown_timeout` (15 s);
- secrets from a `Secret` as environment variables (`BATON_TOKEN`, upstream key);
- config and profiles from a `ConfigMap` or the image;
- `/metrics` scraped from inside the cluster only;
- rate and concurrency limits are per pod.
