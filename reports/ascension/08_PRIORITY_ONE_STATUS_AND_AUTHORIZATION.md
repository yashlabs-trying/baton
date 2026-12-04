# Operation Ascension — Priority One status, blockers and paid-run request

## 1. Status by brief section

| § | Item | Status | Where |
|---|---|---|---|
| 1 | Corrected baseline | done | `01_CORRECTED_BASELINE.md`, README |
| 2 | Reliability qualification | done except original-incident attribution | `04_RELIABILITY_AND_SECURITY.md` |
| 3 | Escape failures: signature, safety, adversarial controls | done; repair narrowed after it proved unsafe | `03_…` §1 |
| 4 | Live causal confirmation (arms A–E) | **prepared, not run** (needs GPU) | `tools/ascension/harness/`, §3 below |
| 5 | Remaining eight failures | done (analysis); H-RW prepared as arm F | `03_…` §2 |
| 6 | Frozen tool-policy requalification | done on BFCL v4 through the production binary; no live task success | `03_…` §3 |
| 7 | Competitive research + local Bifrost/LiteLLM comparison | done for Bifrost and LiteLLM; TensorZero and Agentgateway source-researched but not built | `05_…` |
| 8 | Cache causality | plan ready, not run (needs GPU) | §4 below |
| 9 | Profiling + optimization | done: one confirmed hot spot fixed with A/B | `05_…` |
| 10 | Local gates | see `05_…` §6 | |
| 11 | Paid plan | below; **not authorization** | §5 |

## 2. Blockers

1. **GPU authorization** for live arms (§3) and cache experiments (§4).
2. **WSL logs** from the championship run (tunnel/Baton) to attribute the
   twelve 502s. On the PC: `wsl -e bash -lc "ls -la /tmp/*.log"`.
3. **Rust competitors**: GitHub release downloads are blocked from this
   environment (HTTP 403) and building TensorZero/Agentgateway from source on
   2 vCPUs was not attempted; they stay UNQUALIFIED in the matrix.

## 3. Live causal confirmation — frozen design

- Model/runtime: Qwen2.5-7B-Instruct-AWQ, vLLM (version recorded at start),
  Hermes parser, `--enable-prefix-caching`, same pod for all arms.
- Tasks: the original 20 (development regression) + `fresh_controls10.json`
  (frozen, sha256 `70dd9005…`).
- Arms: A Direct · B LiteLLM · C Baton transparent · D Baton +
  `tool_argument_repair {write_file: content}` (new rules) · E Direct +
  client-side repair · F Direct + `parallel_tool_calls=false`.
- Order: arms interleaved per task (Latin-square rotation), 2 repetitions;
  vLLM prefix cache reset between tasks where the runtime allows it.
- Primary metric: verified success per task (paired wins/losses/ties vs A).
  Secondary: repair activations (`X-Baton-Repairs`), incorrect repairs
  (fresh controls failing because of a repair), tokens per verified success,
  physical calls, wall time.
- Pre-registered decision: D is promoted to "qualified for this model and
  runtime" only if it wins ≥3 of the 4 create tasks in both repetitions, loses
  no task that A passes, and causes 0 incorrect repairs on the fresh
  controls. Otherwise it stays EXPERIMENTAL.

## 4. Cache-causality experiment — design

The previous warm-latency comparison was one sample per arm, every arm got
the same 960 cached tokens, and arm order was fixed.

- Conditions per arm (Direct, LiteLLM, Baton transparent): cold (unique
  prefix, cache reset) and warm (second request on the same prefix).
- Identical effective prompt bytes per pair; arm order randomized per
  repetition; n = 30 pairs per arm.
- Measurements: `vllm:prefix_cache_hits_total` / `…queries_total` deltas
  (the per-response `cached_tokens` field is unreliable in recent vLLM
  versions, a known issue), `vllm:request_queue_time_seconds`,
  `vllm:request_prefill_time_seconds`, TTFT via streaming, backend identity
  from `/version`.
- Expected result if Baton adds nothing cache-specific: equal hit counts
  and latency differences within the A/A spread. Any Baton claim requires a
  difference outside the A/A interval.
- Two-replica follow-up (only if a routing question remains): vLLM's
  `kv_events_config` publishes `BlockStored`/`BlockRemoved` over ZMQ; llm-d's
  precise prefix-cache scorer consumes exactly this stream. Baton has no
  consumer for it; it would be built only if the two-replica run shows
  session-affinity routing leaving measurable TTFT on the table.

## 5. Paid plan (proposal, not authorization)

Prices checked on runpod.io on 2026-12-04; listings disagree between pages,
so the range is given and the console price at booking time decides.

| Campaign | Hardware | Duration | Price range seen | Estimated cost |
|---|---|---|---|---|
| A. Live arms §3 + gateway reliability re-run with `transport_trace` + cache §4 | 1 × RTX 2000 Ada 16 GB (or A40 48 GB) | 60–90 min | RTX 2000 Ada $0.24–0.50/h; A40 $0.44/h community (other listings higher) | about $0.25–1.50 |
| B. Two-replica routing (only if §4 justifies it) | 2 × RTX 2000 Ada | 45–60 min | as above | about $0.40–1.00 |
| Hosted inference | none needed | — | — | $0 |

Before starting: confirm the RunPod balance, the console price, and a hard
spending cap from you. No paid action has been taken.
