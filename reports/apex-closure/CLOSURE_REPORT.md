# Baton — final local engineering closure

Base: `baton-apex-final.bundle`, commit `bf97175674c050ec415548533a97f6f193d2a278`
(tree `1dbeff3f…`, branch `release/apex-engineering-final`); bundle hashes verified
against the Apex II `SHA256SUMS` before cloning. Work branch: `release/apex-engineering-closure`.

## Verdict

**NOT COMPLETE: the mandatory local gates have not been executed.** I could not run Stage 3.
This environment cannot download `gopkg.in/yaml.v3` (the module proxy returns 403), has no
Docker, and has no linked machine. That blocks the genuine full suite, the release binaries, the
container, the binary fault matrix, the benchmarks and the binary soaks. The verdict
"ENGINEERING COMPLETE — READY FOR PRODUCT POLISH" needs a successful
`SOAK=1 bash scripts/apex_final_verify.sh` run on a network-enabled Linux/WSL2 host with Docker.
The script returns `overall=PASS` only when every mandatory step runs and passes.

Stage 2 is done. The fault matrix and the adversarial soak also ran in-process over real TCP. They
found two real defects, which are now fixed (below).

## Stage 2 — the twelve corrections

| # | Correction | Where | Checked here |
|---|---|---|---|
| 1 | A 2xx response counts only if the whole body was read without a transport error and the JSON is a complete `chat.completion` (choices, finish_reason, no error object). | `tools/apex/loadgen` `classify`/`checkJSON` | Regression tests: 200 then premature close (twice), truncated JSON, empty choices, null finish_reason, 200 carrying an error body. All pass with `-race`. |
| 2 | A stream counts only if it has well-formed `data:` events, a finish_reason, a terminal `[DONE]` and nothing after `[DONE]`. | `checkSSE` | Tests: missing `[DONE]`, missing finish, malformed event, malformed line, data after `[DONE]`, error event, empty stream, stream cut mid-way. |
| 3 | A skipped mandatory step (`SKIP_*`, `QUICK`, no `SOAK`) gives `overall=INCOMPLETE` and exit 2, never PASS. | `scripts/apex_final_verify.sh` (`skip`, final block) | `bash -n` only |
| 4 | Each fuzz target records its own exit code. The old code read `$?` after `\|\| rc=1`, so it always printed 0. | `fuzz()` → `fuzz_results.jsonl` | Ran all 9 targets for 60 s each: all exited 0 (`evidence/fuzz_results.jsonl`). |
| 5 | `FuzzUnenforcedSubset` added to the fuzz list. | same | 2.8 M execs, exit 0 |
| 6 | Hash seeds: `python -I` implies `-E`, which ignores `PYTHONHASHSEED`. The script now runs `python3 -P -s` with the seed and records a hash-probe proof per run, plus a control run showing that `-I` ignored the seed. | `seldiff()` | Ran with genuine deps: seeds 0, 15838, 23757 and random. 18,000 cases, **0 mismatches**, same counts as before. Proof is in `evidence/seldiff_hashseed_proof.txt`. Earlier report corrected (`operation-apex/03`, †). |
| 7 | Preregistered regression thresholds are evaluated automatically: final vs rc1 medians, rps ≥ 0.95×, p50 ≤ 1.05× + slack, p99 ≤ 1.15–1.20× + slack, RSS, catalog and structured-output overhead, and zero failed requests. | `tools/apex/perf_thresholds.json`, `perfgate.py`, `perfgate_selftest.py` | The self-test passes: a clean run passes; a 6 % rps drop, a failed sample and a missing activation header each fail exactly the expected check. |
| 8 | Soak subprocess failures fail the step: `loadgen -strict` exit codes, `failed == 0`, Baton alive for the whole run, fd and RSS bounds checked. | `soak_network()` | `bash -n` only |
| 9 | Binary network fault matrix: 25 cases plus resource release. The step fails if the expectation table differs from the committed one. | `tools/apex/faultkit`, `tools/apex/faultmatrix`, step `fault_matrix` | In-process over real TCP: see below |
| 10 | A separate 10-minute adversarial network soak runs after the 30-minute representative network soak, with recovery checks. | `faultkit.Runner.Soak`, `faultmatrix -soak`, step `soak_adversarial` | 10 min in-process: see below |
| 11 | Pinned LiteLLM arm (1.112.0, the version earlier phases measured). It runs if that version is installed; otherwise it is recorded as `UNQUALIFIED`. The script never installs it. | `litellm_arm()`, `tools/apex/litellm_pin.txt` | not run (not installed) |
| 12 | Activation is checked per request. Catalog-on requests must carry `X-Baton-Tool-Catalog-Selected`, and catalog-off requests must not (`-forbid-header`). Structured-output benchmark requests must carry `X-Baton-Response-Validation`. perfgate fails if these checks were not applied. | loadgen, `perf()`, perfgate | unit-tested |

## Fault matrix

The expectations were written from the source and committed before the first run (commit
`4d0e13e`, `fault_matrix_preregistration.jsonl`). Cases:

- refused, DNS, TLS
- EOF before dispatch, EOF after receipt, executed-then-disconnect
- header timeout, idle stall after headers, idle stall mid-stream
- 429, 503 echoing credentials
- malformed JSON, truncated body, partial stream, malformed chunk
- slow upstream, slow client, client cancel, request deadline
- upstream idle close
- backend restart, backend replacement, gateway restart-as-reload (no hot reload exists)
- saturation

Each case checks:

- status
- typed code
- `X-Baton-Dispatch`
- Retry-After
- physical upstream count
- time bound
- completeness
- upstream cancellation
- credential/address leak

Resource release is checked after the cases.

**Run 1 found two defects (both now fixed):**

1. **An upstream stall after the headers was unbounded.** Only the header wait was bounded. A
   request was observed held for 30 s, until the client gave up.
   - **Fix:** `backend.timeout` now also bounds each wait for body bytes. The clock runs only
     inside `Read`, so a slow client does not count against the upstream.
   - The attempt is then canceled, and the client gets `backend_read_error` or
     `backend_stream_error`.
   - Unit-tested, including the slow-consumer case.
2. **A credential leak.** An upstream error body that echoed the bare API key passed it to the
   client.
   - **Fix:** credential values carried by the request (bearer/basic tokens; key, token and secret
     headers) are now scrubbed literally from upstream error bodies and stream error events.
   - This covers the OpenAI and universal backends. Unit-tested.

**Two expectation and harness errors, corrected and recorded:**

- The header timeout returns code `timeout`, not `backend_unreachable`. Go's `net/http`
  `timeoutError` matches `context.DeadlineExceeded`, so this was my misreading, not a Baton
  defect.
- The harness used a 150 ms upstream keep-alive together with the 90 s pool default. That
  triggered the documented keep-alive close race in an unrelated case. The matrix now uses the
  documented setting: `idle_conn_timeout` 700 ms, below the upstream's 1 s keep-alive.

The diff between the preregistered table and the final table is exactly these two rows.

**Result:** 26/26 checks pass, in three consecutive `-race` runs in-process (runs 1–3 are in
`evidence/`). The binary version of the matrix has not run.

## Adversarial network soak

The soak ran in-process: 16 workers for 10 minutes, mixing every fault with healthy traffic, then
recovery checks.

| Run | Conditions | Requests | Unexpected outcomes | Recovery |
|---|---|---|---|---|
| Clean | alone on the 2-CPU sandbox | 76,048 | **0** | upstream active 0; 50/50 healthy requests succeeded afterwards; goroutines 13 → 13 |
| Contended | 2 CPUs shared with the 9 fuzz targets | 52,364 | 113 (0.2 %) | all checks passed |

The 113 unexpected outcomes in the contended run are header and dial waits that exceeded the
matrix's 2 s backend timeout under CPU starvation. That run is kept as evidence, but it is not
counted as a pass.

## Other results here

These were run with genuine dependencies (`-mod=readonly`, verified `go.sum`):

- 35 of 41 packages pass `go vet` and `go test -race`.
- The remaining 6 import `yaml.v3`: `cmd/gateway`, `cmd/gatewayctl`, `internal/controlplane`,
  `internal/gateway`, `internal/model` and `tools/phase11/masi_binding_replay`.
- With the compile-only diagnostic stub, `internal/gateway` passes under `-race`, including the
  matrix. The only failures are the same 10 YAML-decoding tests, which fail by construction. The
  stub is never used for any deliverable.

## Not done (environment-blocked)

- Real `yaml.v3` download, `go mod verify`, and the full real-dependency `test`/`race` suite.
- Release and rc1 binaries. **No release binaries are shipped:** a binary built against the stub
  would not be genuine.
- Docker image and container smoke.
- Binary qualification smoke and binary fault matrix.
- Benchmarks and the performance gate.
- In-process 30 m soak, 30 m binary network soak, 10 m binary adversarial soak.
- LiteLLM arm (classified `UNQUALIFIED` until it runs).
- Live qualification is deferred by design. The sealed holdout was not opened. No paid inference
  or GPUs were used.

## Next step

On a machine with internet access and Docker:

```
git clone baton-apex-closure.bundle baton && cd baton && git checkout release/apex-engineering-closure
SOAK=1 bash scripts/apex_final_verify.sh
```

Then inspect `summary.txt`, `perf_gate.json`, `fault_matrix_results.jsonl`, `soak_network.jsonl`
and `soak_adversarial.jsonl`, not just the exit code.

Expect about 2.5 h, most of it the soaks.
