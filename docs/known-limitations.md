# Known Limitations (Phase 2-6)

These are deliberate, verified limitations, not roadmap promises.

## Environment

1. The development laptop has no CUDA device. Live GPU work was later run on a
   user-supplied RunPod (RTX 2000 Ada 16 GB) with vLLM 0.34.0 and
   Qwen2.5-7B-Instruct-AWQ. That engine version differs from the source-analysis pin
   (`e3844846`), and no SGLang comparison was run.
2. Docker is available only inside WSL; the image was syntax-reviewed but not built or
   run, and the GPU compose profile was not exercised.
3. CPU results use Qwen2.5-0.5B-Instruct Q4_K_M on 4 threads and are capability-limited.
   GPU task results use the 7B AWQ model; they must not be mixed.

## Protocol

- Anthropic Messages and OpenAI Responses are implemented as documented subsets; Claude Code
  and Codex have not been tested with real traffic.
- No tokenizer integration: `context_limit` is not enforced; raw-path token counts are
  zero when the backend does not report usage.
- `n>1` is rejected.
- Reasoning field translation is not implemented; backend fields are passed through.
- No shared KV-cache awareness or multi-replica scheduling.
- No cache-salt/tenant isolation of a shared KV cache.

## Parser / validation

- JSON Schema support is a documented subset. Unknown assertion keywords compile with
  warnings; they are not enforced.
- Type coercion is disabled (the option exists but is a no-op).
- Deep-but-under-limit payloads still cost CPU proportional to bytes.
- The Hermes syntax is the only raw-path tool syntax.
- Whole-input parser throughput is ~13 MB/s on the test laptop with ~24x input
  allocation; suitable for tool-call-sized payloads, not for large-document parsing.
- The corpus is generated around Hermes-like syntax; it is legitimate for the pinned
  model, not a universal model-syntax benchmark.

## Recovery

- R3 native regeneration requires backend support for `tool_choice=required`; it was
  tested with a mock, not live vLLM.
- R4 raw regeneration appends an explicit instruction; it changes the conversation and
  is disabled in the shipped CPU config.
- No exactly-once external tool execution.
- No mid-stream retry after any byte is delivered.

## Operations

- Single process; session state is in memory (optional local JSONL journal).
- Rate limiting is per-process, not distributed.
- No RBAC beyond token→tenant mapping and tool allowlists.
- No HA, leader election, or graceful drain across replicas.
- OTLP export is best-effort JSON over HTTP with a bounded in-memory queue.
- Local performance and soak numbers use a mock backend and are not inference throughput.
  BatonBench's Python mock adds a full hop and GIL contention, so its sequential RPS ratio
  must not be used to optimize Baton without a real-backend requalification.
- Session budgets are opt-in and bounded in memory; they are not a distributed quota.
- TLS termination is supported but certificate management and mTLS are out of scope.
- Windows Application Control intermittently blocks freshly built test binaries; WSL was
  used for authoritative test and race runs.
- OpenCode live integration was completed for one trivial task on the CPU 0.5B
  model; multi-step coding tasks need a GPU-backed model.
- Context length is not enforced by Baton before generation; an oversized prompt is
  rejected by the backend (observed with a 4096-token llama.cpp context).


## Phase 6.5 measured gaps

- The transparent request path is not byte-preserving: Baton decodes to AgentIR
  and re-serializes for the backend, and rebuilds SSE from canonical events. This
  is the cost of validation; measured non-stream overhead is +0.02-0.03 ms p50
  versus the Go reference on the same mock.
- Context control is observation only (context.mode: observe). Early rejection
  needs an authoritative tokenizer; the 16-bytes/token lower bound is not safe
  enough to reject.
- Prefix-affine routing is not implemented: the backend list has one configured
  target. No cache-hit claim is made.
- Admission rejects fast with 503 + Retry-After at the concurrency ceiling; it
  has no bounded wait queue. Measured goodput at 4x offered load remained above
  97% of peak with bounded p99.
- Session repeat counters are in memory (LRU, 65,536 keys) and reset on restart;
  the budget tracker is bounded separately (max_tracked_sessions, TTL). The optional
  JSONL journal grows without rotation; rotate it externally.
- LiteLLM was pinned to version 1.111.1 and its wheel SHA-256 was recorded, but
  the upstream commit 5da7b235 could not be verified because GitHub is
  unreachable from this host.
- Rust LiteLLM gateway was exercised only on its supported non-stream, no-tools
  slice; streaming and tools returned 501.

## Release candidate 0.3.0-rc.1

- **Verification sandbox needs user namespaces.** The agent-task verifier
  (`tools/ascension/harness/sandbox.py`) runs model-written code only inside
  bubblewrap with private mount/PID/IPC/UTS/network namespaces, and fails
  closed when that is impossible. Unprivileged RunPod GPU pods forbid user
  namespaces (`bwrap: No permissions to create new namespace`). The final
  qualification therefore ran the agent loop on the pod with verification
  deferred, kept every task workspace, and verified the workspaces with the
  unmodified verifier on a host where `sandbox.preflight()` passes. The
  sandbox is never disabled to make verification run; no model-written code
  is executed on a host without it. Options on such hosts: verify off-host as
  above, run the pod as a privileged container, or add a gVisor/`runsc`
  backend (not done: no release need).
- **Invalid-output headers on streams.** With `invalid_output: deliver`, if the
  model streamed text before its (invalid) tool calls, response headers were
  already sent; the event is recorded only in the `model_output_invalid` log
  record and `baton_invalid_output_total`.
- **Delivered invalid calls are the model's output, not Baton's.** Clients must
  still validate and authorize calls before executing them (as with any
  OpenAI-compatible server).
- **Tool selection** retention is 97.4% (k=16) at 100 tools on BFCL; lexical
  selection cannot reach 99% there (a third of misses share no word with the
  request). Experimental and off by default.
- **Escape repair** is qualified for one model/runtime; it misses some real
  collapses on purpose (it abstains whenever a `\n` could be intentional).
- **The twelve championship 502s (ASC-001) are unresolved**: not reproduced on
  any tunnel-free path; see `reports/release-candidate/REMAINING_LIMITATIONS.md`.
