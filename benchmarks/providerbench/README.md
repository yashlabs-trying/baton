# ProviderBench

Two profiles, one hard rule: no paid call is made without explicit approval.

## LOCAL (default, zero cost)

```bash
go run ./benchmarks/providerbench -profile local
```

- Starts one loopback mock that speaks all six wire protocols.
- Runs every registered provider through chat, tools, multi-turn tool history,
  structured output, streaming, streaming tools and error fidelity.
- Applies independent protocol assertions (not comparisons against Baton's own
  output) plus authentication checks, credential-leak checks and "important
  parameter dropped" checks.
- Replays deterministic upstream fixtures from
  `tests/providerconformance/fixtures/wire`.
- Writes `reports/phase7/providerbench_local.json`.

There is no external network and no API key is read in this profile.

## LIVE (opt-in, budgeted)

```bash
# Preflight only: reports credential/model readiness and worst-case cost.
go run ./benchmarks/providerbench -profile live

# Paid execution requires BOTH flags below.
PROVIDERBENCH_ALLOW_SPEND=1 go run ./benchmarks/providerbench -profile live --approve-live-spend
```

- 100 paired cases, 200 requests before retries.
- Hard budget default: `$5.00`. Worst-case cost is computed before any call;
  the runner refuses to start if it exceeds the budget.
- Preflights credentials and model ids, and reports providers with no
  credentials or no configured live model. It never guesses.
- Providers reached only through another gateway are not reported as
  live-verified.
- `sampleLiveModels` is a starting point, not a price guarantee. Confirm the
  model id and price with the provider before approving spend.

The offline build intentionally has no credentials, so the live state is
`not live-tested`. See `reports/phase7/providerbench_live_plan.json`.

## Why the contracts are independent

Each protocol check is written from the public API shape (path, required
headers, role mapping, tool schema location, stream signalling, inference
config), not from `compat`'s encoder output. A bug that changes both encoder and
expectation cannot pass.
