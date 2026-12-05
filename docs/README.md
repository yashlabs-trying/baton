# Baton documentation

Documentation for Baton `0.3.0-rc.1` (public beta). Start with the quick start,
then read the section for what you are doing.

## Getting started

- [Installation](getting-started/installation.md) — release archives, checksums, Docker, source, upgrade, uninstall
- [Quick start](getting-started/quickstart.md) — a working gateway in a few minutes, no GPU needed
- [Your first real deployment](getting-started/first-deployment.md) — Baton in front of your vLLM server

## Configuration

- [Configuration reference](configuration/reference.md) — every key, its default and what it does
- [Upstreams and models](configuration/upstreams.md) — backends, model profiles, aliases, execution paths, connection settings
- [Authentication and tenants](configuration/authentication.md) — tokens, tenants, tool allowlists, limits
- [Environment variables](configuration/environment-variables.md)

## Architecture

- [Overview](architecture/overview.md) — components and design rules
- [Request lifecycle](architecture/request-lifecycle.md) — one request from accept to close
- [Deep dive](architecture/deep-dive.md) — hot path, memory, concurrency, with source references
- [Agent optimizations](architecture/agent-optimizations.md) — what is on by default and what is opt-in
- Component specifications: [streaming and recovery](architecture/streaming.md) ·
  [AgentIR](architecture/agent-ir.md) · [parser](architecture/parser.md) ·
  [schema intelligence](architecture/schema-intelligence.md) ·
  [threat model](architecture/threat-model.md) · [decision records](architecture/adr/)

## Integrations

- [OpenAI SDKs, Go and curl](integrations/clients.md)
- [vLLM](integrations/vllm.md) · [SGLang](integrations/sglang.md) · [llama.cpp](integrations/llamacpp.md)
- [Agent frameworks](integrations/agent-frameworks.md)
- [Hosted providers (experimental)](integrations/hosted-providers.md)

## Deployment

- [Docker and Compose](deployment/docker.md)
- [Linux service (systemd)](deployment/linux.md)
- [Behind a reverse proxy](deployment/reverse-proxy.md)
- [Production checklist](deployment/production-checklist.md)
- [Operations](deployment/operations.md) — health, metrics, logs, retries, drain

## Benchmarks

- [Overview and headline results](benchmarks/README.md)
- [Methodology](benchmarks/methodology.md)
- [Live inference](benchmarks/live-inference.md) ·
  [gateway-only overhead](benchmarks/gateway-performance.md) ·
  [agent task correctness](benchmarks/agent-correctness.md) ·
  [stress and regression](benchmarks/stress-and-regression.md)
- [Reproducing the results](benchmarks/reproducibility.md)

## Reference

- [HTTP API](reference/api.md) · [error codes and headers](reference/error-codes.md) ·
  [metrics](reference/metrics.md) · [CLI](reference/cli.md)
- [Experimental features](reference/experimental-features.md)
- [Model profiles](reference/model-profiles.md) ·
  [protocol compatibility](reference/protocol-compatibility.md) ·
  [dependencies](reference/dependencies.md)

## Project

- [Security model](security.md) · [troubleshooting](troubleshooting.md) ·
  [FAQ](faq.md) · [roadmap](roadmap.md) · [known limitations](known-limitations.md)
- [Changelog](../CHANGELOG.md) · [contributing](../CONTRIBUTING.md) ·
  [security policy](../SECURITY.md)
- Evidence: [reports/](../reports/README.md) · research material: [research/](../research/README.md)
