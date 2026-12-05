# Production checklist

Baton is in public beta. Before putting it in front of real agents, go
through this list. [examples/configurations/production.yaml](../../examples/configurations/production.yaml)
applies most of it.

## Security

- [ ] `auth.required: true`, one token per client or agent, each 32+ random
      bytes, provided through `token_env`.
- [ ] TLS: at Baton (`server.tls_cert_file` / `tls_key_file`) or at a
      [reverse proxy](reverse-proxy.md) on the same host.
- [ ] `security.allowed_backend_hosts` lists exactly your inference hosts.
- [ ] The inference server is reachable only from Baton (bind it to loopback
      or a private network; set `--api-key` and `backend.api_key_env` if it is
      shared).
- [ ] `/metrics` is not reachable from outside (proxy rule or firewall), or
      `telemetry.metrics: false`.
- [ ] Per-token tool allowlists (`auth.tokens[].tools`) for agents that should
      only use specific tools.
- [ ] Your agents still authorize every tool call before executing it. Baton
      validates shape, not intent.
- [ ] `BATON_PPROF_ADDR` is unset.

## Behaviour

- [ ] Decide `reliability.invalid_output`: `deliver` (default; clients get
      what the model said, flagged) or `reject` (HTTP 422). Make sure your
      agent handles the one you choose.
- [ ] Experimental features are off unless you have read
      [their limits](../reference/experimental-features.md).
- [ ] `server.write_timeout` stays 0 for streaming; set
      `server.request_timeout` if clients need a hard end-to-end bound.

## Capacity

- [ ] `security.max_concurrent` is close to what your inference servers can
      run at once; `max_concurrent_per_tenant` keeps one agent from taking it all.
- [ ] `security.rate_limit_rps` / `rate_limit_burst` suit your clients.
- [ ] `server.max_body_bytes` fits your largest legitimate conversation.
- [ ] Optional: `server.memory_admission.budget_bytes` if requests are large
      and memory is tight.
- [ ] `backend.idle_conn_timeout` left at the default for vLLM/SGLang (or set
      below the upstream keep-alive).

## Operations

- [ ] Liveness on `/healthz`, readiness on `/readyz`.
- [ ] Graceful stop: your supervisor waits longer than
      `server.shutdown_timeout` before killing.
- [ ] Metrics scraped and alerting on `baton_overload_total`,
      `baton_errors_total{code=~"backend_.*|timeout"}`, `baton_panics_total`
      and the invalid-tool-call ratio ([metrics](../reference/metrics.md)).
- [ ] Logs (JSON lines on standard output) collected; an access log, if you need one, comes
      from your proxy.
- [ ] `batonctl configcheck` runs in your deploy pipeline.
- [ ] If `sessions.journal_path` is set: the file is on a private volume and
      rotated externally.

## Known limits to plan around

- Limits, sessions and budgets are per process; several Baton instances do
  not share them.
- `X-Request-ID` is not forwarded upstream; correlate with Baton's own
  `request_id` in logs.
- Live evidence covers one model family on one GPU type; qualify your own
  model and hardware with the [benchmark harness](../benchmarks/reproducibility.md).
- Full list: [known limitations](../known-limitations.md).
