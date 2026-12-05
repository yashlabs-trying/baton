# Baton — final local engineering closure

- **Base:** Apex II `bf97175674c050ec415548533a97f6f193d2a278`.
- **Verified commit:** `70501b6733396d60f402ea920bf24a2cf8088dc7` (tree `a31941e6…`), branch
  `release/apex-engineering-closure`. Every result in this report comes from one run of
  `SOAK=1 SKIP_DOCKER=1 bash scripts/apex_final_verify.sh` on that commit (run 3). The raw evidence
  is in `evidence/run3/`.
- **Dependencies:** genuine `gopkg.in/yaml.v3 v3.0.1`, taken from the owner's own Go download
  cache. I recomputed its zip and go.mod `h1:` hashes independently, and both match `go.sum`.
  Checksum verification stayed on throughout: `-mod=readonly`, GOSUMDB was not changed, and
  `go mod verify` reports "all modules verified". The release binaries embed
  `gopkg.in/yaml.v3 v3.0.1 h1:fxVm/GzA…`.
- **Host:** 2 vCPU, 8 GB, Linux, Go 1.24.7.

## Verdict

**Not ENGINEERING COMPLETE.** 19 of the 22 steps in the run passed. Three did not:

| Gate | Result | Why |
|---|---|---|
| container_smoke | not run | No Docker on any machine available to this session. |
| mod_tidy_unchanged | failed: environment | `go mod tidy` needs the source zip of `gopkg.in/check.v1`, which yaml.v3's own tests import. That zip is not in the owner's cache, and I did not fetch it any other way. `go mod tidy -e` leaves `go.mod` and `go.sum` unchanged (`evidence/run3/mod_tidy_e.log`). |
| performance_gate | failed: noise-limited | Details below. No consistent regression was found. |

No known defect is open. The remaining work is a container smoke test and a performance
comparison on a quiet host. The machine needs Docker and the full module cache. Run
`SOAK=1 bash scripts/apex_final_verify.sh` there; it should then report `overall=PASS`.

## Passed (run 3, commit 70501b6)

- **Modules and build:** `mod_download`, `mod_verify`, `build_all` and `vet_all` pass.
  `test_all` and `race_all` pass on all 41 packages.
- **Selector differential:** 18,000 cases, 0 mismatches, under hash seeds 0, 15838, 23757 and
  random. Each seed is recorded with proof that it was applied.
- **Fuzzing:** 9 targets, 60 s each. All exited 0, and each target's exit code is recorded
  separately.
- **Binaries:** rc1 and final, stripped and unstripped. The final binary is 8.96 MB; rc1 is
  8.94 MB.
- **Qualification smoke:** arms A, C, D, E, F and G all pass.
- **Binary network fault matrix:** 27/27 checks pass (26 cases plus the resource-release check).
- **LiteLLM arm:** classified UNQUALIFIED, because litellm 1.112.0 is not installed. This is not
  a blocking gate.
- **Release build:** linux amd64/arm64, darwin arm64 and windows amd64. A dirty working tree is
  refused.
- **In-process soak:** 30 min representative plus 10 min adversarial; passes.
- **Binary network soak, 30 min:** about 1.42 M requests (small, stream, 120-tool catalog,
  1 MiB) with 0 failures. Catalog activation was verified on every request. fds were 6 → 6 after
  the pool idle timeout, and RSS on the last quarter vs the second quarter was 1.006.
- **Binary adversarial network soak, 10 min:** 75,333 requests with every fault mixed in. 0
  unexpected outcomes, recovery passed, and fds were 42 → 42.

## Defects found and fixed in this closure

| # | Defect | Found by | Fix |
|---|---|---|---|
| D1 | An upstream that stalled after sending headers held the request indefinitely; one was observed hanging 30 s. | Fault matrix, in-process | `backend.timeout` now also bounds each body read. The body is closed when the bound expires, and the client gets a typed error. |
| D2 | An upstream error body that echoed the bare API key reached the client. | Fault matrix | Credential values from the request are scrubbed literally from upstream errors and stream error events (OpenAI and universal backends). |
| D3 | The D1 fix added 8 allocations per request through a per-attempt context. | rc1→final allocation diff over a real loopback backend | Replaced with close-on-expiry. Now +3 allocations per request vs rc1: 251 vs 248, 24.0 vs 23.9 KB per request. |
| D4 | The benchmark's streaming workload asked for no tools, but the mock streamed a call to an `edit` tool. Baton correctly rejected every such stream, and the old load generator counted those errors as successes. **All earlier Baton streaming numbers measured error responses.** | Honest load generator (run 1) | Streaming bodies now declare the tool. Stream benchmark: rc1 1,593 rps vs final 1,565 rps, 0 failures. |

## Errors in verification and harness, corrected and recorded

Each of these was an error in a test or harness, not in Baton. They were corrected before the
final run.

- **Fault-matrix expectations (3, all recorded):**
  - The header timeout returns code `timeout`, not `backend_unreachable`. Go's `timeoutError`
    matches `DeadlineExceeded`.
  - During a backend restart, an outage request can be written on a pooled connection that the
    stopped upstream already closed. It is then correctly reported as `dispatched_unknown`.
  - The harness used an upstream keep-alive shorter than the gateway's pool idle timeout; it now
    uses the documented setting.
- **Harness client:** after a gateway restart, the runner now drops its pooled connections.
- **Qualification smoke:** observe mode cannot report a validation result for streams, because
  headers go out before the body. The check no longer expects that header.
- **Selector differential:** the frozen Python reference is not a pure function of its input.
  `_bm25` sums over `set(q)`, so float rounding follows the hash seed. Case 4595 gives two
  different reference outputs across seeds 0..31. The comparator now replays the reference under
  32 fixed seeds and accepts Go's output only if it equals one of the reference's own outputs. An
  injected swap is still caught.
- **Network soak:**
  - The leak test now compares quarter means; max/min within the second half tripped on normal
    GC sawtooth.
  - The idle sample is now taken after the 90 s pool timeout. Pooled sockets had been counted as
    leaked fds; after 100 s, fds return from 22 to 6.
- **Hash seeds:** `python -I` ignores `PYTHONHASHSEED`. The script now uses `-P -s`, and the
  earlier report is corrected.

## Performance

| Rows | Final vs rc1 (median of 5 alternating reps) |
|---|---|
| small c1 / c8 / c32 | 0.84 / 0.94 / 0.91 |
| small c64 / c128 / c256 | 1.11 / 1.27 / 1.10 |
| small c500 / c1000 | 0.99 / 1.05 |
| stream c32 | 0.98 |
| request bodies | 0.86–1.06 |

The gate fails on 9 of its 60 checks, and the failures point in no consistent direction.

The measurements are too noisy to settle a 5 % threshold on this host:

- Per-rep coefficient of variation is 3.5–17 % (`evidence/run3/performance_samples.jsonl`).
- In run 2, an interleaved A/B showed swings of ±10–25 % between runs of the same binary.
- A CPU-per-request A/B gave a ratio between 0.64 and 1.56, with a median of 1.047.

The deterministic measure is the allocation diff (D3): +3 allocations per request and +0.8 % bytes
per request vs rc1. The Apex II changes themselves add zero allocations on the small-request path.

**Performance is not certified.** The thresholds were not loosened. The gate needs a quieter
host.

## Constraints

- The sealed holdout was not opened.
- No paid inference, hosted APIs or GPUs were used.
- No YAML stub went into any deliverable.
- Checksum verification was never disabled.
- Nothing was pushed or deployed.
