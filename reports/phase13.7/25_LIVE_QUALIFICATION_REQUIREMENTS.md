# 25 Live qualification requirements

**Bundle:** `baton-phase13.7-live-validation-bundle.zip`, which contains `benchmarks/phase13_7`, the arm configs, the frozen hypotheses and this report.

**Authorization.** The run needs one GPU pod (an RTX A4000-class card is enough), serving vLLM 0.10.2 and Qwen2.5-7B-Instruct-AWQ with the Hermes parser and prefix caching, at the default keep-alive. It needs explicit authorization: `LIVE_AUTHORIZED=1`. Estimated time:
- **Preregistered run (2 repetitions):** 90–150 GPU minutes.
- **Minimal run (`REPS=1`):** 45–75 minutes.

No AICredits or Composio calls are made.

**Steps (`run_live.sh`):**
1. Regenerate and validate the holdout, and check it against the commitment `c9add7c4…2346`.
2. Start the tunnel with a verbose log.
3. Build the 13.6 binary from `d2d42d4` and the 13.7 binary from the head.
4. Start the arms:
   - A Direct;
   - B LiteLLM 1.112.0;
   - C 13.6 Baton with always-on MASI;
   - D 13.7 transparent, with `idle_conn_timeout` 4 s and the trace on;
   - E 13.7 with MASI `recover`;
   - F Direct with the client applying the transform.
5. Run 48 tasks × 2 repetitions per arm, with arm order randomized per repetition from a seed.
6. Snapshot vLLM metrics between arms.
7. Run the warm-latency protocol: 30 pairs for each of A, B and D.
8. Run the preregistered analysis.

**Preregistered endpoints** (`evidence/frozen_live_hypotheses.json`):

| ID | Claim | Test |
|---|---|---|
| L1 | D: 0 client-visible transport errors, and ≥95% of trajectories identical to A | count and identity |
| L2 | D non-inferior to A | Newcombe paired 95% CI lower bound > −5 points |
| L3 | E non-inferior to A | as L2 |
| L4 | E > D on multi-line code creation | one-sided exact McNemar p < 0.05 |
| L5 | E vs F | descriptive |

Decision rules: promote recover only if L1–L4 pass and no family regresses by more than one task.

**Still required beyond this bundle:**
- Composio read-only accounts.
- Hosted multi-model spend.
- A two-replica GPU setup for routing.
- 500 / 1,000 concurrency and soak runs.
- Pinning the model weights revision.
