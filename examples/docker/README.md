# Docker Compose (no GPU)

Baton's container in front of the quick-start mock upstream.

```bash
cd examples/docker
export BATON_TOKEN=dev-token
docker compose up --build -d        # builds the image from the repository root
BATON_TOKEN=dev-token bash ../curl/requests.sh
docker compose logs baton
docker compose down
```

Once `ghcr.io/yashlabs-trying/baton:0.3.0-rc.1` is published you can skip the
build: `BATON_IMAGE=ghcr.io/yashlabs-trying/baton:0.3.0-rc.1 docker compose up -d --no-build`.

Baton is published on `127.0.0.1:8080` only. The image runs as a non-root
user on a distroless base; its default config is
`/app/configs/baton.docker.yaml`, overridden here by `./baton.yaml`.
For a GPU setup see [`../../deploy/docker-compose.yaml`](../../deploy/docker-compose.yaml)
and [`../../docs/deployment/docker.md`](../../docs/deployment/docker.md).
