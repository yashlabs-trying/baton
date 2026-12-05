# syntax=docker/dockerfile:1
FROM golang:1.26.11-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=0.3.0-rc.1
ARG COMMIT=unknown
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w \
      -X github.com/yashlabs-opensource/baton/internal/version.Version=${VERSION} \
      -X github.com/yashlabs-opensource/baton/internal/version.Commit=${COMMIT}" \
      -o /out/baton ./cmd/gateway && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w \
      -X github.com/yashlabs-opensource/baton/internal/version.Version=${VERSION} \
      -X github.com/yashlabs-opensource/baton/internal/version.Commit=${COMMIT}" \
      -o /out/batonctl ./cmd/gatewayctl

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/baton /usr/local/bin/baton
COPY --from=build /out/batonctl /usr/local/bin/batonctl
COPY --chown=nonroot:nonroot configs /app/configs
COPY --chown=nonroot:nonroot profiles /app/profiles
COPY --chown=nonroot:nonroot examples /app/examples
COPY --chown=nonroot:nonroot deploy/data /app/data
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/baton", "-config", "/app/configs/baton.docker.yaml"]

