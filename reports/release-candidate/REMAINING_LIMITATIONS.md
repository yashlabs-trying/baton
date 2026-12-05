# Remaining limitations — release candidate 0.3.0-rc.1

Nothing here blocks a public beta under the release gate; each item is either
outside default functionality or an evidence gap stated plainly.

## Not re-measured live

GPU access was requested for a targeted live requalification (invalid-call
recovery, SSH-tunnel 502 on real vLLM, transparent-mode correctness, escape
repair, tool selection). A new pod was started, but the pod's Jupyter token
was not available to this session, so **no new live GPU measurement exists
for the RC**. What stands in for it:

| Item | Evidence used instead | Gap |
|---|---|---|
| Invalid-call recovery (R-1) | exact-shape replay of all 18 recorded live events through the RC binary, streaming and non-streaming; fuzzing | agent task outcomes under `deliver` not re-run live (in Phase B none of the 18 events changed an outcome; `deliver` gives clients what Direct gave them) |
| Transparent correctness | unchanged code path for valid output; full suite, fault matrix, qualification smoke | no new paired A/C run |
| Escape repair (R-5) | the six exact live write_file arguments from Phase B are still repaired; 0 false repairs on 2,258 held-out cases | no new live D/E run |
| Tool selection | unchanged policy; offline BFCL | — |
| R-4 | real OpenSSH tunnel + vLLM-shaped upstream (5 s keep-alive) | loopback tunnel, no GPU, no internet RTT |

## Open defects

| ID | Severity | Status | Description |
|---|---|---|---|
| ASC-001 | P2 | MITIGATED | The twelve championship 502s: the keep-alive close race reproduces on the same topology (2.4% with the old 90 s idle, 0% with the 4 s default), but round r3 recorded only aggregates, so the historical failures cannot be attributed; its slow successful requests are unexplained |
| R-6 | P2 | UNRESOLVED (experimental, off) | Tool-selection retention 97.4% (k16) at 100 tools; no lexical variant reached 99%; semantic retrieval would be needed |
| RC-1 | P3 | open | `X-Request-ID` is not forwarded upstream, so per-request joins with vLLM logs need Baton's own records |
| RC-2 | P3 | open | An unauthenticated request with a non-JSON content type gets 415 before 401 (pre-existing; leaks only the media-type requirement) |
| RC-3 | P3 | open | On a stream whose text was already sent, `deliver` cannot add diagnostic headers; the log record and metric still record the event |
| ASC-024 | P3 | MITIGATED | Verifier sandbox needs user namespaces (RunPod forbids them); documented, never disabled |

## Behaviour changes users must know (not defects)

- Default `invalid_output: deliver`: Baton now returns invalid model tool calls
  instead of failing the request. Clients that relied on Baton to block such
  calls must set `invalid_output: reject` (422). Delivered calls carry
  `X-Baton-Invalid-Output: delivered` and must be validated by the client
  before execution, as with any OpenAI-compatible server. Allowlist
  enforcement is unchanged.
- Status codes: 422 (was 502) for rejected model output; 504 (was 502) for
  deadlines; 429 (was 503) for per-credential limits.

## Environment limitations of this verification

- The unmodified `Dockerfile` could not be built in this sandbox: a
  TLS-intercepting proxy breaks `apk` inside the build. The image was built
  from the same Dockerfile plus two lines that trust the sandbox CA (not
  committed) and passed the container smoke (11/11). **Build the unmodified
  Dockerfile once on a normal host before publishing.**
- One model family (Qwen2.5-7B-Instruct-AWQ) and one GPU type (RTX 2000 Ada)
  have live evidence. Other models, runtimes, multi-replica routing,
  TensorZero and Agentgateway comparisons are unqualified.
- Gateway-only numbers come from a 2-vCPU host without CPU pinning.
