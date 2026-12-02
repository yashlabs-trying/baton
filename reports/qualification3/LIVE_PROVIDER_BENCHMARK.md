# Live provider benchmark — Stage E (prepared, not executed)

Hard stop respected: **no paid API call was made**.

## Plan

- 100 paired cases, 200 initial requests across Baton and LiteLLM 1.111.1,
  plus only explicitly budgeted retries.
- Equivalent model ids, params, prompts and tool schemas per pair.
- Hard budget **$5.00**, enforced against conservative worst-case token cost
  before dispatch.
- Credential and model preflight; missing credentials are **NOT TESTED**.

Command:

```bash
PROVIDERBENCH_ALLOW_SPEND=1 go run ./benchmarks/providerbench \
  -profile live --approve-live-spend
```

The runner refuses to start if worst-case exceeds the budget. It is intentionally
disabled in this offline environment because no provider credentials are set.

## Q3 preflight result

```
ready=0 budget=$5.00 worst_case=$0.0000 within=true approved=false
```

| State | Providers |
|---|---:|
| ready (credential + live model) | 0 |
| no credentials | 12 |
| no live model configured | 92 |
| not live-capable (self-hosted/AWS) | 10 |

Machine-readable: `evidence/providerbench_live_plan.json`.

## Consequence

- **No provider is live-verified.**
- No correctness, latency, usage, streaming or cost claim is made against live
  providers in Q3.
- Providers reached only through a local LiteLLM proxy are not live-verified.

## To execute later

1. Install credentials and confirm current cheap model ids/prices.
2. Set `PROVIDERBENCH_ALLOW_SPEND=1` and approve explicitly.
3. Run, then record actual cost, correctness, latency, usage, streaming and
   error fidelity per pair.
4. Reconcile spend against the $5 cap including retries.
