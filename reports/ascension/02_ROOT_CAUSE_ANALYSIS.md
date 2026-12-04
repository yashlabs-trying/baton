# Operation Ascension — P0 checkpoint: root-cause analysis

Scope of this checkpoint: brief Part VI and §66 items 1–7, using only evidence
that already exists plus local (free) experiments. No GPU, hosted model or
other paid resource was used. Everything below that needs paid execution is
listed in §8 and has **not** been run.

Branch: `feature/operation-ascension`, based on `70501b6` (`baton-apex-closure-verified`).

## 1. Candidate identity

| Item | Finding | Evidence |
|---|---|---|
| Verified candidate | `70501b6733396d60f402ea920bf24a2cf8088dc7`, tag `baton-apex-closure-verified`, branch `release/apex-engineering-closure` (tip `a5dfdaf`, docs/evidence only) | `github.com/yashlabs-trying/baton` |
| Championship source | Local worktree `C:\Users\yashs\baton-ultimate-championship` at `f83b541` = `70501b6` + one commit touching only `championship/agents/probe_models.py` and its evidence | `git log -1 --stat f83b541` |
| History | `70501b6` sits on a rewritten "light" history (`f09416d Baseline (light)`); it is **not** a descendant of `e94b8e2`. The R3 coercion branch built on `e94b8e2` was ported as a separate commit (§7). | `git merge-base` |
| Release binary SHA-256 | Reported `bb665bea…`; **not independently re-verified in this checkpoint** | `ULTIMATE_RESULTS.md` |

## 2. The twelve HTTP 502s and the 7.4 RPS round

### 2.1 What the raw evidence contains

`championship/results/rtx_gateway_1k_3rounds.jsonl` holds one aggregate line per
10-second round. The full sequence, in execution order:

| Round | ok | failed | RPS | p50 ms | p95 ms |
|---|---:|---:|---:|---:|---:|
| direct_r1 / litellm_r1 / baton_r1 | 282 / 191 / 278 | 0 | 28.2 / 19.1 / 27.8 | 1123 / 1684 / 962 | 1637 / 3055 / 1982 |
| direct_r2 / litellm_r2 / baton_r2 | 351 / 269 / 345 | 0 | 35.1 / 26.9 / 34.5 | 893 / 1177 / 891 | 2540 / 2400 / 947 |
| direct_r3 / litellm_r3 | 278 / 309 | 0 | 27.8 / 30.9 | 1230 / 1064 | 2364 / 2570 |
| **baton_r3** | **74** | **12 × 502** | **7.4** | **4166** | **5339** |
| baton_r4 | 158 | 0 | 15.8 | 2267 | 3400 |
| baton_r5 | 298 | 0 | 29.8 | 840 | 2363 |

**What does not exist:** per-request records, request IDs, Baton logs, Baton
metrics, transport attempt traces, SSH tunnel logs, vLLM metrics or GPU
telemetry for that interval, and any Direct/LiteLLM round running during the
degraded window. The championship config ran with `telemetry: {log_level:
error, metrics: false}` and no `transport_trace`, and at `70501b6` Baton
emitted **no log record at any level for a gateway-returned 502** (see D1).
The incident therefore cannot be causally reconstructed from records.

### 2.2 What the evidence does establish

1. **The slowdown was not inside Baton.** At c=32 with `max_concurrent: 64`
   Baton never queues, and its own processing is sub-millisecond. Yet the
   *successful* requests in baton_r3 had p50 4.2 s (3.4–4.9× normal), and
   baton_r4 — with **zero** failures — still ran at p50 2.3 s. Elevated
   latency without failures, persisting across ~20 s, points to the upstream
   path (SSH tunnel, network to the pod, or the backend).
2. **The path.** Loadgen → Baton (WSL) → `127.0.0.1:18000`, an `ssh -L`
   forward (`benchmarks/phase13_6/start_local.sh`, `phase13_7/run_live.sh`) to
   the RunPod pod → vLLM. Every arm shared that single SSH TCP connection, so
   packet loss or congestion on it stalls all channels at once.
3. **Ruled out as the 502 source:** admission (would be 429/503), tool-call
   validation (`body-1k.json` has no tools), response-format validation
   (`observe` never rejects), gateway queueing (see 1). Upstream HTTP 502s
   passed through are possible but not distinguishable without records.
4. **Most probable class (hypothesis, not proven):** upstream transport
   failures (EOF/reset on tunnelled connections) during a path degradation,
   each surfaced by Baton as `502 backend_unreachable` and, correctly, not
   replayed because `connection_replay` was off.

**Classification: ABSTAIN on attribution.** No Baton code defect is shown by
the evidence; two Baton product defects that made the incident
un-diagnosable or that create the same symptom were found and fixed (D1, D2).

### 2.3 Controlled reproduction (`tools/ascension/repro502`)

One process runs a vLLM-like upstream (300–450 ms latency, 5 s keep-alive
idle timeout like vLLM/uvicorn) behind an SSH-`-L`-like TCP forwarder with
40 ms one-way delay, starts Baton as a subprocess, and drives identical
traffic at Direct and at each Baton configuration. Results:
`evidence/repro502_summary.jsonl` (per-request records are reproducible with
the command in §9).

| Scenario | Arm | Requests | OK | Failures | Upstream started |
|---|---|---:|---:|---|---:|
| S1 steady | Direct (Go client) | 433 | 433 | 0 | 433 |
| S1 steady | Baton, idle 4s (championship config) | 430 | 430 | 0 | 430 |
| S1 steady | Baton, idle 90s (previous default) | 434 | 434 | 0 | 434 |
| S1 steady | Baton, idle 90s + stale_only replay | 430 | 430 | 0 | 430 |
| S1 steady | Baton, new default (unset → 4s) | 432 | 432 | 0 | 432 |
| S2 channel reset | Direct (Go client) | 1507 | 321 | 1154 × transport_eof, 32 × transport_reset | 351 |
| S2 channel reset | Baton, idle 4s (championship config) | 1459 | 318 | 1141 × status_502/backend_unreachable/dispatched_unknown | 350 |
| S2 channel reset | Baton, idle 90s (previous default) | 1469 | 319 | 1150 × status_502/backend_unreachable/dispatched_unknown | 349 |
| S2 channel reset | Baton, idle 90s + stale_only replay | 1454 | 318 | 1136 × status_502/backend_unreachable/dispatched_unknown | 348 |
| S2 channel reset | Baton, new default (unset → 4s) | 1458 | 317 | 1141 × status_502/backend_unreachable/dispatched_unknown | 349 |
| S3 keep-alive race | Direct (Go client) | 960 | 791 | 162 × transport_eof, 7 × transport_reset | 791 |
| S3 keep-alive race | Baton, idle 4s (championship config) | 960 | 960 | 0 | 960 |
| S3 keep-alive race | Baton, idle 90s (previous default) | 960 | 775 | 185 × status_502/backend_unreachable/dispatched_unknown | 775 |
| S3 keep-alive race | Baton, idle 90s + stale_only replay | 960 | 960 | 0 | 960 |
| S3 keep-alive race | Baton, new default (unset → 4s) | 960 | 960 | 0 | 960 |

Readings:

- **S1 (control):** all arms 0 failures; Baton adds no measurable latency at this scale.
- **S2 (tunnel channel reset + 1.5 s of failed channel opens):** Baton turns
  every transport failure into exactly one `502 backend_unreachable` with
  `X-Baton-Dispatch: dispatched_unknown`, where a direct client sees
  EOF/reset. Successes are equal, upstream work is equal (no amplification).
  About 32 requests per arm had already started inference upstream when the
  reset hit; replaying them would have duplicated that work, which is why
  replay stays off by default. This is the most likely shape of the
  championship incident: the 12 502s are what a direct client would have
  recorded as transport errors.
- **S3 (keep-alive race):** bursts separated by about the upstream's 5 s
  idle timeout. With the **previous shipped default** (`idle_conn_timeout`
  unset = 90 s) Baton returned 502 on 185 of 960 requests (19.3%), about the
  same rate as a plain Go client (169/960). Baton's own records flag every
  one as `stale_conn: true`. Upstream "started" counts equal successes, so
  every failed request was lost before the upstream ran it. The
  championship's explicit 4 s setting and the new default both return 0.

### 2.4 Defects found and fixed

- **D1 — gateway 5xx left no record (fixed).** Every response with status ≥ 500
  now emits one `request_failed` record at error level: request id, status,
  error code, retryable, physical and gateway attempts, elapsed ms, backend,
  upstream status, dispatch certainty, keep-alive-race flag and transport
  class (`eof`, `reset`, `timeout`, `refused`, `upstream_idle`…). No prompt
  content, argument values, upstream addresses or credentials. Tests:
  `internal/gateway/failurelog_test.go` (stream and non-stream; checks no URL
  or prompt leaks; 4xx not logged; mutation check: the test fails with the
  call removed).
- **D2 — unsafe default pool idle bound for self-hosted runtimes (fixed).**
  `backend.idle_conn_timeout` unset meant 90 s while vLLM/SGLang close idle
  keep-alive connections at 5 s. It now defaults to 4 s when `backend.name` is
  a self-hosted runtime (vllm, sglang, llamacpp, tgi, lmdeploy); explicit
  values and hosted providers are unchanged. Test:
  `internal/controlplane/transportdefaults_test.go`; effect measured in S3.
  Trade-off: after ≥4 s idle the next request opens a new upstream
  connection (one extra TCP round trip; no TLS on typical self-hosted HTTP).

## 3. The c=128 overload run

Source: `championship/evidence/live_tool_calls_overload_*.jsonl` (200 requests
per arm, c=128, client timeout 90 s, arms run in the order Direct, LiteLLM,
Baton, Baton+MASI). Per-file pod identity is not recorded; the brief places it
in Round 1 (A40).

| Arm | Success | 503 (fast) | Client timeouts | Success latency p50 |
|---|---:|---:|---:|---:|
| Direct | 77 | 0 | 123 | 63.3 s |
| LiteLLM | 41 | 0 | 159 | 48.2 s |
| Baton | 1 | 136 | 63 | 20.4 s |
| Baton+MASI | 64 | 136 | 0 | 79.3 s |

- **Backend saturation, not a gateway control failure.** Even the clean 50-call
  A40 run took a median 22.9–30.6 s per single forced tool call with
  `max_tokens: 96`; Direct completed only 77/200 within 90 s. Backend capacity
  for this workload was about 1–2 requests/s.
- **Admission behaved as configured:** 136 of 200 rejected immediately with
  503 (median 0.35 s), bounded at `max_concurrent: 64`.
- **Real gap:** Baton admitted 64 requests the backend could not finish inside
  the client's 90 s deadline. Baton+MASI finished all 64 with a median of
  79 s, right at the edge, so the 1-vs-64 difference between the two Baton
  arms is not attributable to either configuration. Deadline- or
  backend-aware admission is a P1 hypothesis (ASC-009), not a confirmed
  defect.

## 4. Why every arm completed 8/20

Source: `championship/results/realwork_*.jsonl` (A40, 4 arms) and
`rtx_realwork_*.jsonl` (RTX 2000 Ada, 3 arms); `evidence/task_matrix.json`,
`evidence/failure_taxonomy_by_arm.json`.

- At temperature 0 the outcome of **every task is identical** in Direct,
  LiteLLM and Baton-transparent on both pods: the same 8 tasks pass, the same
  12 fail for the same reasons. The comparison is effectively one sample per
  task, not 20 independent trials per arm.
- Failure taxonomy (Direct, RTX): 4 × literal `\n` written into Python source
  (`create_001–004`), 4 × config file overwritten without the existing `name`
  key (`config_081–084`), 2 × arithmetic error (`data_096/098`), 2 × invalid
  JSON written to a file (`sequential_126/127`).
- **Gateway-preventable: 4 of 12.** The literal-`\n` failures are model output
  of the form `"content": "def f():\\n    return 155"`. Baton already ships an
  opt-in, tool/field-scoped correction for exactly this
  (`reliability.tool_argument_repair`), which was **off** in the championship.
  Offline counterfactual (`tools/ascension/escapereplay`, which calls the
  production `reliability.ValidateCalls` on the recorded tool calls, then runs
  the task's verifier logic on the result): it fixes **4/4 create tasks in
  every arm** on both pods, and 5/5 literal-`\n` failures in the MASI arm.
  Negative control: of 70 `write_file` calls in tasks that succeeded, it
  changed **0**. Predicted effect: 12/20 instead of 8/20 with
  `tool_argument_repair: {enabled: true, tools: [write_file], fields: [content]}`.
  **This is a prediction from recorded outputs, not a measured live result.**
  Later turns could differ once the file content changes. It needs one live
  matched run (§8), and these 20 tasks are now development evidence.
- **Not gateway-preventable without semantic rewriting:** the config, arithmetic
  and invalid-JSON-content failures are wrong model decisions about file
  content. A gateway would have to invent or change values; out of scope.
- **The "7.6% fewer prompt tokens" is not an efficiency result.** It comes
  entirely from `q2_fix_052`. The model called a tool that does not exist
  (`import_module`). Baton's strict validation returned
  `502 unknown_tool` and the harness ended the task, which had already
  succeeded. Direct and LiteLLM forwarded the call, the harness answered
  "unknown tool" twice, and the task spent 2,169 more prompt tokens. The same
  pattern produced the A40 difference. Equal success, fewer tokens, but the
  mechanism is an error terminating the loop, not an optimization.

## 5. The MASI regression (A40: 7/20 vs 8/20)

Task-level: MASI **gained** `create_001`, **lost** `fix_051` and `fix_052`. Both
losses are the literal-`\n` failure: MASI changed generation enough to move
the `\n` defect from one task to two others. Its token and time savings come
largely from failing early. For example, `sequential_126` used 681 prompt
tokens under MASI against 4,384 without it, and failed in both, and three
config tasks became `value 0` failures in short runs (305–797 prompt tokens). With the
double-escape repair counterfactual, the MASI arm also reaches 12/20.
**Hypothesis:** the measured regression is the literal-`\n` defect
redistributed, not a MASI-specific failure mechanism. A40 sample: 1 run per
task, so this is not established.

## 6. Measurement-method defects in the championship harness

These affect earlier competitive claims and are recorded so they are not repeated:

1. **Fixed arm order with identical inputs.** `live_tool_calls.py` always runs
   Direct first and sends every arm the same tool slugs. Direct is
   systematically slowest when it runs first: RTX 50-call run, median 7.2 s
   vs 2.8–3.2 s; A40, 30.6 s vs 22.9–26.3 s. Likely cause, unverified: backend
   warm-up or structured-output grammar caching. The reported "Baton 9.0 RPS
   vs Direct 4.2 RPS" (`live_tool_calls_summary.json`) is an ordering
   artifact, not a Baton advantage.
2. **Cache probe has one sample per arm per state.** All three arms got
   exactly 960 cached prompt tokens from vLLM; Baton did nothing
   cache-specific. The warm-latency gaps (942/845/755 ms) are single samples
   over an internet SSH tunnel and are **UNQUALIFIED**, not a 19.9% advantage.
   The script's `prefix_cache_queries` delta is always 0 while hits are 960,
   so its regex probably matches the wrong series.
3. **Gateway rounds run sequentially per arm,** and Baton got five rounds
   against three for the others. No control arm ran during the degraded
   window, so tunnel and backend variance cannot be separated from gateway
   behavior.

## 7. Code changes on `feature/operation-ascension`

| Change | Type | Status |
|---|---|---|
| D1 `request_failed` record for every 5xx | defect fix | KEEP (tests + mutation check) |
| D2 4 s default `idle_conn_timeout` for self-hosted runtimes | defect fix | KEEP (test + repro S3) |
| `tools/ascension/repro502` controlled reproducer | harness | KEEP |
| `tools/ascension/escapereplay` counterfactual replay | harness | KEEP |
| R3 schema-guided coercion (ported from `feature/phase15-schema-coercion`) | opt-in feature, default off | EXPERIMENTAL: unit and gateway tests only; no live evidence; none of the 12 championship failures is a type-coercion case |

Verification run: `go build ./...`, `go vet ./internal/...`, full `go test ./...`
(all packages ok), `go test -race` on gateway, backend, controlplane and
reliability (ok).

## 8. Needs explicit authorization (not run)

1. **One matched live run of the 20 tasks** with Baton
   `tool_argument_repair {write_file: content}` against Direct, interleaved arm
   order, with the RTX 2000 Ada pod or equivalent. This confirms or refutes
   the 12/20 prediction (§4). Then run on fresh tasks, since these 20 are
   development evidence.
2. **Gateway rounds re-run** with `transport_trace: true`, the D1 build, the
   tunnel run with `-v -E tunnel.log`, vLLM `/metrics` captured per round,
   and Direct, LiteLLM and Baton **interleaved round by round**.
3. Before either: verify current pod price, balance and model availability,
   and get a spending cap from you.

## 9. Reproduce

```bash
go build -o /tmp/baton ./cmd/gateway
go build -o /tmp/repro502 ./tools/ascension/repro502
/tmp/repro502 -baton /tmp/baton -profiles profiles/models -out /tmp/r502 -bursts 30
# counterfactual: JSONL of {task_id, arm, path, arguments} on stdin
go run ./tools/ascension/escapereplay < calls.jsonl
```
