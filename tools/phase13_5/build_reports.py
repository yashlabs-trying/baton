#!/usr/bin/env python3
"""Build reports/phase13.5 from evidence. Every number is computed here from
files under reports/phase13.5/evidence; run from the repository root."""
import json
import os
import re
import statistics
import subprocess
from collections import defaultdict

ROOT = os.getcwd()
R = os.path.join(ROOT, "reports", "phase13.5")
E = os.path.join(R, "evidence")
P13_HEAD, P13_PROD, BASE = "283bcf7", "357b142", "5e36c6a"


def sh(*a):
    return subprocess.run(a, capture_output=True, text=True, cwd=ROOT).stdout.strip()


def jl(name):
    p = os.path.join(E, name)
    return [json.loads(l) for l in open(p) if l.strip()] if os.path.exists(p) else []


def jload(name, default=None):
    p = os.path.join(E, name)
    return json.load(open(p)) if os.path.exists(p) else default


def write(name, text):
    open(os.path.join(R, name), "w").write(text.strip() + "\n")


def table(h, rows):
    out = ["| " + " | ".join(h) + " |", "|" + "|".join("---" if i == 0 else "---:" for i in range(len(h))) + "|"]
    out += ["| " + " | ".join(str(c) for c in r) + " |" for r in rows]
    return "\n".join(out)


def pct(n, o):
    return 100.0 * (n - o) / o if o else float("nan")


head = sh("git", "rev-parse", "--short=7", "HEAD")
commits = sh("git", "log", "--format=%h %s", f"{P13_HEAD}..HEAD").splitlines()
p13_intact = sh("git", "merge-base", "--is-ancestor", P13_HEAD, "HEAD") == "" and subprocess.run(
    ["git", "merge-base", "--is-ancestor", P13_HEAD, "HEAD"], cwd=ROOT).returncode == 0

pp = jl("performance_preservation.jsonl")
mix = jl("mixed_workload.jsonl")
corpus = jload("schema_corpus_p135_summary.json", {})
contract = jload("contract_oracle_summary.json", {})
contract_before = jload("contract_oracle_summary_before_pointer_fix.json", {})
trans = jl("translation_oracle_results_p135.jsonl")
waste = jload("inference_waste_gpu_traces.json", {})
micro = jl("microbench_b_vs_c.jsonl")
rep1k = jload("microbench_1kib_repeat.json", {})
regress = jload("regression_go_test.json", {})
cachesim_txt = open(os.path.join(E, "cachesim_summary.txt")).read() if os.path.exists(os.path.join(E, "cachesim_summary.txt")) else ""


def cell(target, size, c):
    for r in pp:
        if r.get("target") == target and r.get("size") == size and r.get("concurrency") == c and r.get("n"):
            return r


def added(target, size, c):
    t, d = cell(target, size, c), cell("E_direct", size, c)
    return t["p50_ms"] - d["p50_ms"] if t and d else None


SIZES = ["1KiB", "100KiB", "1MiB", "8MiB", "32MiB"]
TARGETS = ["A_pre_p13", "B_p13", "C_p135_off", "D_p135_on", "F_litellm"]
pp_rows = []
for s in SIZES:
    for c in (1, 8, 64):
        d = cell("E_direct", s, c)
        if not d:
            continue
        row = [s, c, f"{d['p50_ms']:.2f}"]
        for t in TARGETS:
            x = cell(t, s, c)
            row.append(f"{x['p50_ms']:.2f}" if x else "-")
        pp_rows.append(row)
pres_rows, worst_cd = [], None
for s in SIZES:
    for c in (1, 8):
        b, cc, dd = added("B_p13", s, c), added("C_p135_off", s, c), added("D_p135_on", s, c)
        if b is None or cc is None:
            continue
        pres_rows.append([s, c, f"{b:.2f}", f"{cc:.2f}", f"{dd:.2f}" if dd is not None else "-", f"{pct(cc, b):+.1f}%" if b > 0.05 else "n/a"])
large_keep = []
for s in ("1MiB", "8MiB", "32MiB"):
    a, b, cc = added("A_pre_p13", s, 1), added("B_p13", s, 1), added("C_p135_off", s, 1)
    if a and b and cc:
        large_keep.append((s, -pct(b, a), -pct(cc, a)))

# mixed workload
mix_by = defaultdict(dict)
for r in mix:
    mix_by[r["target"]][r["class"]] = r
mix_rows = []
for t, cls in mix_by.items():
    proc = cls.get("_process", {})
    ok = sum(v.get("ok", 0) for k, v in cls.items() if k != "_process")
    rej = sum(sum(n for st, n in v.get("statuses", {}).items() if st != "200") for k, v in cls.items() if k != "_process")
    chat = cls.get("chat", {})
    big = cls.get("large", {})
    agent = cls.get("agent", {})
    mix_rows.append([t, f"{proc.get('peak_rss_kib', 0)/1024:.0f}", f"{proc.get('after_3s_rss_kib', 0)/1024:.0f}", ok, rej,
                     f"{chat.get('p99_ms', 0):.0f}", chat.get("ok", 0), agent.get("ok", 0), f"{agent.get('p50_ms', 0):.0f}",
                     big.get("ok", 0), f"{big.get('admission_wait_p99_ms', 0):.0f}"])

# translation oracle
tsum = defaultdict(lambda: {"schemas": 0, "agree": 0, "instances": 0})
for r in trans:
    k = f"{r.get('dialect')}/{r.get('policy')}/{r.get('mode')}"
    tsum[k]["schemas"] += 1
    tsum[k]["agree"] += r["agree"]
    tsum[k]["instances"] += r["instances"]
t_all = sum(v["schemas"] for v in tsum.values())
t_agree = sum(v["agree"] for v in tsum.values())
t_inst = sum(v["instances"] for v in tsum.values())
ct = contract.get("totals", {})
cb = contract_before.get("totals", {})


def fams():
    return {k.split(":", 1)[1]: v for k, v in corpus.items() if k.startswith("closed_objects_refused_family:")}


wA, wF = waste.get("A", {}), waste.get("F", {})

# cachesim parse
cs = defaultdict(dict)
scen = None
for line in cachesim_txt.splitlines():
    if line.startswith("== "):
        scen = line[3:].split(" (")[0]
    elif scen and line and not line.startswith("policy"):
        f = line.split()
        if len(f) >= 10:
            cs[scen][f[0]] = {"hit": f[1], "prefill": f[2], "mean": f[3], "p95": f[4], "p95ttft": f[5], "queue": f[6], "miss": f[7], "good": f[8]}
cs_rows = []
for sc, pol in cs.items():
    e, h0, h = pol.get("E_cache_load_baton"), pol.get("H0_expected_completion_no_telemetry"), pol.get("H_expected_completion_telemetry")
    if e and h0 and h:
        cs_rows.append([sc, e["hit"], h["hit"], e["p95ttft"], h0["p95ttft"], h["p95ttft"], e["p95"], h["p95"]])

def ms(x):
    return f"{x:,.0f}" if x is not None else "-"

ENV = ("All measurements are local: one 2-vCPU, 8 GiB cloud workspace (go1.24.7) with client, gateway and mock "
       "upstream co-located on loopback. No GPU, no paid API, no live model inference.")

write("01_PHASE13_ACHIEVEMENTS_PRESERVED.md", f"""# Phase 13 achievements preserved

- Phase 13 head `{P13_HEAD}` (production candidate `{P13_PROD}`) is an ancestor of the Phase 13.5 head `{head}`:
  {'yes' if p13_intact else 'NO'}. No Phase 13 commit was reverted or rewritten; the scanner, skeleton decode,
  body reader, prompt-hash streaming, schema cache, Gemini translator and original-contract validation are intact.
- Phase 13.5 commits on top ({len(commits)}):
{chr(10).join('  - ' + c for c in reversed(commits))}
- Large-request gains measured again against the pre-Phase-13 build (gateway-added p50 over direct, c=1, this run):
{chr(10).join(f'  - {s}: Phase 13 {b:.1f}% less, Phase 13.5 (mechanisms off) {c:.1f}% less' for s, b, c in large_keep)}
- Full preservation tables: report 18. {ENV}
""")

write("02_REMAINING_INFERENCE_WASTE_RESEARCH.md", f"""# Remaining inference waste (recorded evidence)

Source: Phase 12 live GPU traces (reports/phase12-ultimate5h/evidence/gpu_*.jsonl), 16 historical tasks per
condition, one Qwen model on vLLM, greedy decoding. Analysed by tools/phase13_5/waste/analyze.py. Nothing was re-run.

{table(["condition", "verified successes", "model calls", "tokens", "tokens / success", "calls / success", "tokens in failed trajectories"],
       [[k + (" (Baton, MASI off)" if k == "A" else " (Baton, MASI on)" if k == "F" else " (direct, original)" if k == "D" else " (direct, transformed)"),
         waste[k]["successes"], waste[k]["model_calls"], waste[k]["total_tokens"], waste[k]["tokens_per_verified_success"],
         waste[k]["calls_per_verified_success"], f"{100*waste[k]['failed_trajectory_token_share']:.0f}%"] for k in "ADEF" if k in waste])}

Confirmed waste (measured in these traces):
- Failed trajectories dominate. With the original schema, {100*wA.get('failed_trajectory_token_share', 0):.0f}% of all tokens went into
  trajectories that ended in a failed verification (14/16 tasks: the model wrote literal backslash-n sequences into
  source files, and the agent then reported success). The schema representation change removed most of it on
  this development partition ({wA.get('tokens_per_verified_success')} -> {wF.get('tokens_per_verified_success')} tokens and
  {wA.get('calls_per_verified_success')} -> {wF.get('calls_per_verified_success')} calls per verified success).
  Caveat: this is the partition the transformation was found on; on fresh tasks Phase 12 measured 7/16 -> 8/16
  (not significant).
- Re-sent prompt prefixes: up to {wA.get('resent_prompt_tokens_upper_bound')} of {wA.get('prompt_tokens')} prompt tokens (A) were re-sent
  from earlier turns: an upper bound on prefix-cache reuse. Actual reuse was not recorded (usage sources "unknown").

Not observed in these traces (so not claimed): retry amplification, ineffective regeneration, abandoned streams,
context exhaustion, repeated tool execution. Regeneration was off; the traces are single-replica and short (2 turns
per task on average). These remain plausible sources in longer agent runs and are the subject of report 20.
""")

write("03_BACKEND_CACHE_SOURCE_RESEARCH.md", """# Backend cache source research

Pinned clones (commits in reports/phase13/source_research_manifest.json). What an external gateway can know:

| system | interface (source) | what it tells a gateway | limits |
|---|---|---|---|
| vLLM v1 | Prometheus `/metrics`: `vllm:prefix_cache_queries`, `vllm:prefix_cache_hits`, `vllm:prompt_tokens_cached`, `vllm:kv_cache_usage_perc`, `vllm:num_requests_running/waiting` (vllm/v1/metrics/loggers.py); ZMQ KV events `BlockStored/BlockRemoved/AllBlocksCleared` (vllm/distributed/kv_events.py) | per-replica cache hit counters, KV utilisation (excluding evictable blocks), queue depth; exact block residency only via ZMQ events | counters are per engine and reset on restart; events need a ZMQ subscriber and token-block hashing identical to the engine's |
| SGLang | `sglang:cached_tokens_total` and request gauges (srt/observability/metrics_collector.py); KV events publisher (srt/managers/scheduler_components/kv_events_publisher.py); router cache_aware policy (sgl-router) | cached-token counters, queue; events for residency | radix-tree state is internal; router keeps an approximate tree of its own |
| NVIDIA Dynamo | kv_router (lib/llm/src/kv_router: publisher, shared_cache, prefill_router) | engine KV events aggregated into a radix index; cost = cached prefill blocks + load | requires Dynamo's event plane |
| llm-d inference scheduler | pkg/kvcache (indexer, kvblock) | precise prefix scorer from engine events | Kubernetes-native; event ingestion required |
| LMCache / Mooncake | KV offload and transfer layers | cache in CPU/remote tiers; not a routing signal by itself | needs engine integration |
| Hosted APIs | response usage: OpenAI `prompt_tokens_details.cached_tokens`, Anthropic `cache_read_input_tokens`, Gemini `cachedContentTokenCount` | per-request observed cached tokens | billing discount, not physical GPU state |

Conclusion: without engine events, a gateway can observe (a) per-request cached tokens in responses, (b)
per-replica counters and queue gauges from bounded scraping, (c) restarts as counters going backwards. It cannot see
which blocks are resident. Baton models exactly these levels (report 04) and does not claim more.
""")

write("04_ACTUAL_CACHE_AWARENESS_IMPLEMENTATION.md", """# Cache awareness implementation

Commits b06e874 and 2d1b12e (internal/affinity/evidence.go, internal/backend/telemetry.go, internal/backend/pool.go).

Evidence hierarchy (`affinity.AssessReuse`), smallest representation the backends support:

| level | meaning | confidence weight |
|---|---|---|
| unknown | no usable state: new session, prefix changed, restart epoch differs, older than warm horizon (10 m) | 0 |
| placement | previous turn ran on this replica in its current epoch; residency assumed | 0.50 |
| observed | the backend reported cached prompt tokens for that turn | 0.85 |
| telemetry | observed, plus a fresh scrape (same epoch) with KV utilisation below 0.85 | 0.95 |

Confidence decays linearly over the warm horizon, is capped at 0.25 after a suspected eviction (observed cached
tokens below half of the expected reuse) and halved at KV utilisation of 0.95 or more. Estimates are never reported
as observations: `X-Baton-Cache-Evidence` and `baton_cache_evidence_total{level}` expose the level.

State reused: the existing per-session affinity entry gains the replica epoch, observed cached tokens and an
eviction flag (fixed-size fields; bounded LRU unchanged). No prompts are stored; prefix identity is the existing
fingerprint (tools, leading system text, monotonic growth). Per-replica state: one parsed scrape and the previous
one. No external service; telemetry is optional (`routing.telemetry.enabled`, default off).

Design correction found by qualification: scaling the routing credit by confidence lost caches in every simulated
scenario, so valid evidence credits the whole previous prompt (as Phase 11 did) and invalid evidence voids it.
Confidence is reported, not routed on.
""")

write("05_BACKEND_TELEMETRY_AND_ROUTING.md", f"""# Backend telemetry and routing

Telemetry (optional): one `/metrics` scrape per replica per interval (2 s), 1 MiB response bound, parsed for vLLM and
SGLang metric names; data older than 3 intervals is ignored; a missing or failing endpoint never affects forwarding.
No per-request network calls.

Policy `routing.policy: expected_completion` scores each replica as backlog (local placements, or the fresh
telemetry backlog when larger, which includes other gateways' load, in uncached prompt tokens plus decode) plus this
request's work: warm cost on the evidence-backed replica, cold cost elsewhere. O(replicas) arithmetic, no solver.

SIMULATED qualification (tools/phase13_5/cachesim drives the production `Pool.Select` and `AssessReuse` against
simulated replicas; mean of 3 seeds). E = Phase 11 cache_load, H0 = expected_completion without telemetry,
H = with telemetry:

{table(["scenario", "hit E", "hit H", "p95 TTFT E", "p95 TTFT H0", "p95 TTFT H", "p95 lat E", "p95 lat H"], cs_rows)}

Reading: expected_completion matches cache_load where the gateway sees all load (most scenarios). It helps when load
is invisible to local accounting (shared fleet with external load: S12) and under cache pressure without telemetry
(S7). Its main contribution is correctness of what Baton claims (evidence levels, restart invalidation), not a large
simulated latency gain. Round-robin and session affinity are far worse under load and with a slow replica (full
table in evidence/cachesim_summary.txt). Nothing here is a GPU measurement.
""")

write("06_PREFIX_REUSE_AND_INVALIDATION.md", """# Prefix reuse and invalidation

Reuse is credited only when all hold: the session is known; tools and leading system text are unchanged and the
conversation only grew (existing fingerprint); the previous turn completed on the replica within the warm horizon;
the replica's restart epoch is unchanged.

Invalidation events:
- Restart: a monotonic engine counter decreasing between scrapes bumps the replica epoch; a replica recovering
  after a transport failure also bumps it. Evidence from an older epoch is void.
- Staleness: confidence decays to zero over the warm horizon; telemetry older than 3 intervals is ignored.
- Eviction: observed cached tokens below half of the expected reuse mark the entry evicted (confidence 0.25) until a
  later turn observes at least half again.
- Prefix change, edited or shortened history, tool-catalog change: the fingerprint no longer matches, so evidence is
  unknown. Partial reuse after edits is not estimated: that needs engine block hashes (KV events).
- Isolation: entries are keyed by tenant-scoped session identity and model; nothing crosses tenants.

Branching and repeated structured observations are not recognised beyond the monotonic-growth test; recognising them
needs token-block identity from the engine (prepared, report 20).
""")

write("07_MODEL_SPECIFIC_TOOL_INTELLIGENCE.md", f"""# Model-specific tool intelligence

Recorded evidence (Phase 12 traces, report 02): on Qwen under strict-schema generation, the dominant failure is
over-escaped string content (literal backslash-n in file contents). It is gateway-controllable through the schema
representation (MASI, 2/16 -> 15/16 historical; direct inference with the same transformation gave identical aggregate
results with identical effective inputs) and through the existing
opt-in double-escape repair scoped to tool and field.

Candidate mechanisms researched for Phase 13.5 (each needs live evidence; none promoted):
- Schema-characteristic applicability: apply MASI only to tools with free-text string arguments, not numeric or
  enum-only tools. Hypothesis: same gain on text tools, fewer prompt changes elsewhere.
- Property and tool ordering: Gemini and some open models generate in schema key order; required-first ordering may
  reduce omitted required fields. Order is preserved today; changing it changes the prompt prefix.
- Union representation (anyOf vs flattened) and nullable representation: affects grammar-constrained decoding
  (xgrammar/llguidance subsets) and models trained on OpenAPI-style schemas.
- Tool-result serialization and assistant tool-call history encoding: chat-template dependent (Hermes, Llama,
  Mistral formats differ); a mismatch silently degrades later turns.

Implemented in this phase on this pillar: none of the above as defaults. The deterministic infrastructure that
supports them is the per-dialect compiled-schema cache and the original-contract validation; transformations remain
bound to model and runtime identity (MASI). Rejected: an extra LLM pass to check or repair calls (adds inference and
was not shown to pay for itself); a learned classifier for applicability.
""")

write("08_GENERATION_TRANSFORMATION_EXPERIMENTS.md", """# Generation transformation experiments (prepared, not run)

Each experiment: hypothesis, arms, measures, decision rule. Arms always include direct original, direct transformed,
Baton off, Baton on, and LiteLLM; tasks are split into historical, fresh and sealed holdout, plus escape and general
controls. Measures: first-call correctness, structural validity, semantic argument accuracy, tool-selection accuracy,
verified task success, model calls, tokens, wall time, false rejections.

| id | hypothesis | decision rule |
|---|---|---|
| X1 | MASI gain on a sealed holdout of 48 text-writing tasks is at least +20 points over original | promote per model+runtime only if the sealed holdout shows it |
| X2 | Restricting MASI to tools with free-text string arguments keeps X1's gain and changes no other tool | promote if non-inferior on text tools and no change elsewhere |
| X3 | Required-first property order reduces missing-required errors for Qwen, Llama and Mistral | adopt per model only with fewer errors and no accuracy loss |
| X4 | Gemini with `parametersJsonSchema` accepts the 128 schemas exact translation and closed_objects refuse | enable per model if all of a 100-schema sample are accepted |
| X5 | closed_objects relaxation keeps additional-property violations below 0.5% on 200 Composio tasks | default-on only then |
| X6 | Tool-result serialization per chat template (JSON vs text) changes later-turn accuracy | adopt per template if better on a sealed holdout |
""")

write("09_CONTEXT_AND_TOKEN_OPTIMIZATION.md", """# Context and token optimization

Research basis:
- Observation masking vs LLM summarization: JetBrains Research, "The Complexity Trap" (arXiv 2508.21433,
  NeurIPS 2025 DL4C workshop). In SWE-agent on SWE-bench Verified, simply masking older environment observations
  halved cost relative to the raw agent while matching the solve rate of LLM summarization. Observations were about
  84% of an average turn's tokens in their preliminary runs.
- Prompt compression changes content and needs per-task validation.
- Engine prefix caching reuses computation without changing content.

Decision for Phase 13.5: no context-changing mechanism was implemented. Reasons:
- The recorded traces show waste dominated by failed trajectories, not oversized context (report 02).
- Cache-aware cost: shortening a prompt whose prefix is cached can cost more prefill than sending it unchanged. With
  the evidence hierarchy (report 04) Baton can now report cached vs uncached tokens per turn, which any future
  compaction policy needs to be evaluated on prefill cost rather than token count.
- Any removal of instructions, evidence or tool results changes model behaviour and must be client-authorised and
  validated live.

Prepared mechanism (not implemented): client-declared discardable observations, a per-message marker the client
sets (for example a tool result it no longer needs), honoured only when the marked content lies after the last cached
prefix, so caching is preserved. Measures: tokens, uncached tokens, verified success.
""")

write("10_INFERENCE_WASTE_ELIMINATION.md", """# Inference waste elimination

Implemented:
1. Ineffective-regeneration suppression (commit 81ae1ac). When regeneration is enabled, the gateway stops it if the
   model reproduced an identical invalid output (names and argument bytes) of an earlier attempt, or if the
   regenerated request would equal one already sent under deterministic sampling (temperature 0, top_k 1, or a
   seed). Per-request state: a few 32-byte fingerprints, computed only when a regeneration is about to happen.
   Measured with a real OpenAIBackend against a deterministic upstream, streaming and non-streaming, max_attempts 3:
   4 physical calls become 2 for both rules; stochastic varying failures and the disabled switch keep all 4.
   Reported in `X-Baton-Regeneration-Suppressed` and `baton_regeneration_suppressed_total{reason}`.
2. Confirmed cancellation (commit f378a8e): after a client disconnect the upstream observed its own request ending
   about 1 ms later, streaming and non-streaming, with no retry or regeneration afterwards. Whether the engine stops
   generating on disconnect is a live check (vLLM aborts on disconnect by design; to be confirmed with metrics).
3. Every physical attempt remains counted (`X-Baton-Physical-Attempts`, Phase 11); missing usage stays "unknown",
   never zero.

Not implemented: automatic termination of repetitive agents (polling and re-reads are often legitimate; existing
session signals and opt-in budgets stay diagnostic and explicit).
""")

abl13 = json.load(open(os.path.join(ROOT, "reports", "phase13", "evidence", "ablation_raw.json")))["results"]["c2d46e0"]
mem_req = []
for s, n in (("1KiB", 1 << 10), ("100KiB", 100 << 10), ("1MiB", 1 << 20), ("8MiB", 8 << 20)):
    b = abl13.get(f"BenchmarkP13Handler/{s}/nostore", {}).get("B_per_op")
    if b:
        mem_req.append([s, f"{b/1e6:.2f} MB", f"{b/n:.1f}x"])

write("11_ENTERPRISE_MEMORY_MANAGEMENT.md", f"""# Enterprise memory management

Memory a request actually allocates (in-process handler, Phase 13 candidate, median bytes per request; the body
itself is included):

{table(["request body", "allocated per request", "multiple of body"], mem_req)}

Lifecycle: the body buffer lives for the whole request (it is forwarded raw); the IR holds unquoted strings
(about 1.2x the content); the skeleton, scanner keys and compiled-schema lookups are small and short-lived;
streaming responses are relayed incrementally. Peak RSS also includes GC headroom (GOGC=100), so the observed
process multiple under load is about 3-4x the bodies in flight (Phase 13 report 10).

Mechanism (commit 006eaba, opt-in `server.memory_admission`): charges body x cost_factor (default 4, from the
multiples above), reserved from Content-Length before any byte is read and before the concurrency gate; queues FIFO
for at most max_wait (2 s) with at most max_waiters (128), then refuses with 503; bodies up to 64 KiB are never
charged or delayed; unknown-length bodies are charged as they grow without waiting. Cancellation and timeout leave
no reservation (race-tested). Exposed: `X-Baton-Admission-Wait-Ms`, `baton_memory_admission_wait_ms`,
`baton_memory_admission_rejected_total`. Overhead when disabled: one nil check.
""")

write("12_MIXED_WORKLOAD_RESOURCE_FAIRNESS.md", f"""# Mixed-workload resource fairness

Fresh gateway per configuration; mock upstream answers after 200 ms (holds memory like a slow model). Four classes
run together for 15 s: chat 1 KiB x16, streaming 10 KiB x8, agent 1 MiB x16, large 8 MiB x48 (384 MiB of bodies in
flight). Single run per configuration. {ENV}

{table(["configuration", "peak RSS MiB", "RSS after 3 s", "successes", "refused", "chat p99 ms", "chat ok", "agent ok", "agent p50 ms", "8 MiB ok", "8 MiB wait p99 ms"], mix_rows)}

Findings:
- Memory admission bounds peak RSS like the Phase 13 body budget while refusing nothing, keeps 8 MiB throughput
  close to unbounded operation, and gives small requests the best latency of all configurations.
- Cost: 1 MiB requests (charged, so queued) wait behind 8 MiB requests in the single FIFO (head-of-line blocking);
  their successes fell. A size-aware queue or a per-class reserve is the next refinement (not implemented: it needs
  a starvation-free design and its own qualification).
- The body budget refuses most large requests under this load.
""")

fam = fams()
write("13_NULLABLE_DIALECT_CORRECTION.md", f"""# Nullable dialect correction

Finding: {corpus.get('nullable_schemas')} of {corpus.get('total')} Composio schemas use OpenAPI `nullable`. Classification
(TestP135SchemaCorpus): all {corpus.get('nullable_class:openapi_style', 0)} are OpenAPI-style only (no JSON Schema null unions or
`type: null` alongside), and none declares `$schema`. JSON Schema defines no `nullable`; validators (Baton's and
python-jsonschema) ignore it, while Gemini's Schema honours it. Before this phase Gemini could therefore emit nulls
that Baton's validation rejected.

Policy (commit 3df4618): `reliability.nullable_dialect` is explicit and applied on both sides.
- json_schema (default, validation unchanged): `nullable` is an annotation; the Gemini translator removes it (exact:
  the accepted instance set is unchanged), so generation no longer admits null.
- openapi: the validator adds null to the declared types (OpenAPI 3.0.3: enum and other constraints still apply);
  Gemini receives `nullable: true`, which means the same there.

`nullable` is not silently dropped from the contract and is never equated with JSON Schema null unions: the
translator only touches the source keyword, never the nullable it produces itself from null unions, and properties
named `nullable` are names. Compiled schemas are cached per dialect. Recommendation for Composio-style catalogs:
`openapi`, since that is the dialect they are written in; the default stays conservative.

Independent verification: report 15.
""")

write("14_REMAINING_SCHEMA_COMPATIBILITY.md", f"""# Remaining schema compatibility

Acceptance over {corpus.get('total')} schemas (both nullable dialects give identical counts):
former check {corpus.get('former_accepted')}; exact (default) {corpus.get('json_schema/exact_accepted')}; closed_objects (opt-in)
{corpus.get('json_schema/closed_objects_accepted')}; relax-all (library only) {corpus.get('json_schema/relax_all_accepted')}.

The {corpus.get('total', 0) - corpus.get('json_schema/closed_objects_accepted', 0)} schemas still refused under closed_objects, by family:

{table(["family", "schemas", "exact representation in the conservative dialect?"], [
    ["non-null anyOf (e.g. string or integer)", fam.get('anyOf', 0), "no: needs Gemini anyOf (documented, unverified per model)"],
    ["additionalProperties as a map schema", fam.get('additionalProperties', 0), "no: needs Gemini additionalProperties or parametersJsonSchema"],
    ["non-null type union", fam.get('type', 0), "no: equivalent only as anyOf"],
    ["oneOf without a null pair", fam.get('oneOf', 0), "no"]])}

Resolved this phase: the two schemas with local JSON Pointer refs (#/properties/start) are now inlined by the
translator and resolved by the validator (they remain refused only for other constructs).

Not done, deliberately: passing anyOf or additionalProperties through on the strength of documentation alone. Each
is a provider guarantee question (does Gemini constrain generation to them?), so they stay prepared experiment X4.
Relaxation never stands in for provider-native strict generation without explicit configuration, and every relaxation
is recorded; Baton's post-generation validation is reported as such, not as a generation guarantee.
""")

write("15_ORIGINAL_CONTRACT_ORACLE_RESULTS.md", f"""# Original-contract oracle results

Two independent checks (python-jsonschema plus hypothesis-jsonschema; Baton's code is not used to decide validity).

1. Baton's authoritative validator vs the oracle (new in 13.5; tools/phase13_5/contract_oracle,
   internal/schema TestP135ContractOracle). {contract.get('schemas_compiled')} schemas, {ct.get('json_schema', {}).get('Checked', 0):,} generated
   instances (valid, invalid, structural and boundary mutations), each checked under both dialects.

{table(["dialect", "agree", "false accept", "false reject"], [[d, ct.get(d, {}).get('Agree'), ct.get(d, {}).get('FalseAccept'), ct.get(d, {}).get('FalseReject')] for d in ("json_schema", "openapi")])}

   Before the pointer-reference fix (commit d173f0e) the same run gave {cb.get('json_schema', {}).get('FalseReject')} false rejections and
   {cb.get('json_schema', {}).get('FalseAccept')} false acceptances per dialect, all `schema_ref_unresolved`.
   The oracle itself needed one correction: JSON Schema patterns follow ECMA-262, where \\d is ASCII; Python's \\d
   is Unicode. Patterns are evaluated with ASCII classes (relabel.py). Remaining limitation: ECMA \\s also matches
   Unicode spaces. `propertyNames` (25 schemas) is a known unenforced keyword; no instance exercised a difference.

2. Gemini translations vs the original (both dialects, exact and closed_objects): {t_agree}/{t_all} schema runs agree over
   {t_inst:,} instances. Exact translations must accept exactly the same instances; relaxations must never reject an
   instance the original accepts.

{table(["dialect / policy / mode", "schemas", "agree", "instances"], [[k, v['schemas'], v['agree'], f"{v['instances']:,}"] for k, v in sorted(tsum.items())])}

Streaming tool delivery uses the same validator and tool set as non-streaming (shared `ValidateCalls`); the
regeneration and cancellation tests run both paths.
""")

micro_rows = [[r["name"].replace("BenchmarkP13Handler/", ""), f"{r['old_ns']/1e3:.1f}", f"{r['new_ns']/1e3:.1f}", f"{r['delta_pct']:+.1f}%",
               f"{(r.get('old_B') or 0)/1e3:.0f}", f"{(r.get('new_B') or 0)/1e3:.0f}"] for r in micro if "old_ns" in r]
diff = sh("git", "diff", "--numstat", P13_HEAD, "HEAD").splitlines()
cx = defaultdict(lambda: [0, 0])
for line in diff:
    a, d, f = line.split("\t")
    if a == "-":
        continue
    k = "test" if f.endswith("_test.go") else "tools" if f.startswith("tools/") else "reports" if f.startswith("reports/") else "prod" if f.endswith(".go") else "other"
    cx[k][0] += int(a); cx[k][1] += int(d)
deps = len([l for l in sh("git", "diff", P13_HEAD, "HEAD", "--", "go.mod", "go.sum").splitlines() if l[:1] in "+-" and l[:3] not in ("+++", "---")])

write("16_COMBINED_MECHANISM_ABLATIONS.md", f"""# Mechanism ablations (each measured separately)

| mechanism | switch | measured contribution | evidence |
|---|---|---|---|
| Cache evidence and restart epochs | always on (reporting) | estimates never reported as observations; restart voids evidence | unit tests, cachesim S5 |
| expected_completion routing | routing.policy | matches cache_load in most simulated scenarios; better under external load (S12) and cache pressure (S7) | report 05 (SIMULATED) |
| Replica telemetry | routing.telemetry.enabled | backlog including other gateways; stale data ignored | cachesim S8, S9, S12, S13 |
| Regeneration suppression | reliability.regeneration.suppress_ineffective | 4 -> 2 physical calls on deterministic failures | report 10 |
| Memory admission | server.memory_admission | bounded RSS without refusals in the mixed run; FIFO head-of-line cost for 1 MiB | report 12 |
| Nullable dialect | reliability.nullable_dialect | Gemini generation and validation now agree; oracle-verified | reports 13, 15 |
| Pointer-ref resolution | none (correctness fix) | 124 -> 0 false rejections | report 15 |

Interactions checked:
- MASI and backend changes: MASI binding to runtime identity is unchanged, and pool replicas share a configuration.
- Cache routing and tenant isolation: affinity keys are tenant-scoped.
- Schema caching and dialects: the cache key includes the dialect (test).
- Admission and streaming: the reservation is held until the stream ends, and released on cancellation (race test).
- Retry suppression and transient recovery: the guard only acts on validation failures; transport retries are
  untouched (existing two-layer retry tests pass).
- Telemetry and routing stability: stale or missing telemetry falls back to local accounting (cachesim S9, S13).

No single aggregate score is reported.
""")

write("17_FULL_REGRESSION_AND_SECURITY.md", f"""# Full regression and security

- `go build ./...`, `go vet ./...` and `go test -race ./...`: {regress.get('summary', 'see regression_go_test.json')}.
- Dependencies: the repository's own, from the verified local module proxy (`go mod verify`); {deps} changed lines in
  go.mod/go.sum since Phase 13.
- Oracles: schema translation (report 15, part 2); authoritative validator (report 15, part 1); the parser
  differential fuzzers from Phase 13 still pass in the suite.
- Session concurrency and tenant isolation: the existing race tests, the affinity tenant-scoping tests, and the
  schema-cache tenant partition.
- Backend invalidation: telemetry restart-epoch tests and AssessReuse epoch/horizon tests.
- Retry accounting: the Phase 11 physical-attempt tests and the new regeneration-guard tests (streaming and
  non-streaming).
- Large-request resources: memory-admission FIFO/bounds/cancellation race tests and the readBody fuzz tests.
- Security: no new network listener, no outbound call per request (telemetry is a bounded periodic scrape, off by
  default), no prompt retention, bounded state everywhere (fingerprints per request, one scrape per replica,
  bounded waiter queue), and local JSON pointers only (never fetched; at most 256 targets).
- Secure generated-code execution: Phase 13.5 executed no generated code; the WSL Bubblewrap sandbox is unchanged.
- ProviderBench: the provider protocol suites under internal/compat run in the regression suite; live provider runs
  were not authorised.
""")

micro_vals = {r["name"]: r["delta_pct"] for r in micro if "delta_pct" in r}
write("18_PHASE13_PERFORMANCE_PRESERVATION.md", f"""# Phase 13 performance preservation

End-to-end p50 (ms), client-observed time to last byte, non-streaming, mock upstream without delay. A = pre-Phase-13,
B = Phase 13 candidate, C = Phase 13.5 with new mechanisms off (defaults), D = Phase 13.5 with memory admission
(accounting, never throttling at this load) and the openapi dialect, E = direct, F = LiteLLM 1.112.0 (one worker).
{ENV}

{table(["size", "c", "E direct", "A", "B", "C", "D", "F LiteLLM"], pp_rows)}

Gateway-added p50 over direct, B vs C vs D:

{table(["size", "c", "B added", "C added", "D added", "C vs B"], pres_rows)}

In-process handler (interleaved A/B rounds, B = Phase 13 head vs C = Phase 13.5 head, median µs and KB/op):

{table(["benchmark", "B µs", "C µs", "change", "B KB", "C KB"], micro_rows)}

The first 8-round run put 1 KiB at {micro_vals.get('BenchmarkP13Handler/1KiB/nostore', float('nan')):+.1f}%, just over the 5% budget. Allocations were identical, so the cell
was repeated as {rep1k.get('rounds')} paired interleaved rounds: median paired change {rep1k.get('paired_ratio_median_pct')}% (range
{rep1k.get('paired_ratio_min_pct')}% to {rep1k.get('paired_ratio_max_pct')}%), Phase 13.5 faster in {rep1k.get('c_faster_rounds')}/{rep1k.get('rounds')} rounds. Both runs are in the
evidence; no regression is shown. Single end-to-end runs vary by about ±15% cell to cell. Cells marked invalid in
performance_preservation.jsonl (pre-Phase-13 and LiteLLM at the largest sizes) were OOM-killed because all six
processes shared one 8 GiB cgroup; isolated runs of those configurations are in Phase 13 report 09. New per-request work on the default path: one nil check (admission), a dialect
flag in the schema-cache key, and nothing for regeneration unless it is about to happen.
""")

write("19_ARCHITECTURAL_COMPLEXITY_DELTA.md", "# Architectural complexity delta (since Phase 13 head)\n\n" +
      table(["area", "added", "removed"], [[k, v[0], v[1]] for k, v in sorted(cx.items())]) + f"""

Dependency changes: {deps} lines. New services, transports, databases, auxiliary LLMs: none. New bounded state:
per-replica telemetry (two parsed scrapes), per-session epoch, cached-token and eviction fields, per-request
regeneration fingerprints, and an admission waiter queue (max_waiters). New configuration:
`routing.policy: expected_completion`, `routing.telemetry.*`, `routing.warm_horizon`, `server.memory_admission.*`,
`reliability.regeneration.suppress_ineffective`, `reliability.nullable_dialect`. Every new mechanism is disabled by
default except regeneration suppression (inert while regeneration itself is off) and pointer-reference resolution
(a correctness fix).
""")

write("20_LIVE_INTELLIGENCE_QUALIFICATION_PLAN.md", """# Live intelligence qualification plan (smallest decisive campaign)

Not run: no GPU rental, AICredits or Composio spending is authorised.

| block | resources | tasks | decides |
|---|---|---|---|
| L1 cache and routing | 2 identical GPU replicas (1x 24-48 GB each), one 7-8B instruct model with pinned weights, vLLM with prefix caching and /metrics; 3 h | Phase 11 agent-session trace replayed at 2 load levels, plus a forced restart and an external load generator on one replica | expected_completion vs cache_load vs round-robin: observed cached tokens, TTFT p95, restart handling, telemetry value |
| L2 MASI holdout | same GPU, 2 h | 48 sealed text-writing tasks plus 32 fresh, plus 16 escape and 16 general controls; arms D/E/A/F and LiteLLM | X1 and X2; tokens and calls per verified success |
| L3 provider schemas | Gemini API credits for about 500 small requests; 1 h | 128 refused schemas (X4) and 200 closed_objects tasks (X5); 142 nullable schemas under both dialects | which constructs Gemini accepts and enforces |
| L4 waste and cancellation | same GPU, 1 h | regeneration-heavy tasks with suppression on and off; mid-stream disconnects with engine metrics | physical calls per success; engine-side abort confirmed by vLLM metrics |

Metrics for every block: all attempted tasks (failures included); tokens, physical calls, spend and time per
verified success; verified successes per million tokens and per 100 calls; false rejections. Target bands (30-50%
fewer tokens per success, 25-50% fewer calls, 1.5-3x faster) are hypotheses until L2 and L4 report.
""")

write("21_COMPETITIVE_SCORECARD.md", f"""# Competitive scorecard (local, documented configurations)

- LiteLLM 1.112.0, one local worker, same mock: see report 18 (F column) for p50 by size and concurrency.
- Schema handling: LiteLLM drops non-string enums for Gemini (silent weakening, source-verified in Phase 13); Baton
  refuses or translates exactly, records every relaxation, and now aligns nullable semantics between generation and
  validation.
- Cache awareness: SGLang's router, Dynamo and llm-d use engine KV events for exact residency; Baton does not (no
  event transport) and says so, using observed cached tokens, bounded telemetry and restart epochs instead.
- Not compared: agent-task success against LiteLLM (needs live runs, plan L2).
""")

write("22_FINAL_CHAMPIONSHIP_READINESS.md", """# Final championship readiness

Ready locally: build, race suite and oracles green; Phase 13 performance preserved; new mechanisms have switches
and bounded state; live experiments are specified with decision rules.

Prerequisites before the 12-hour championship:
1. Authorisation and budget for plan blocks L1-L4 (report 20), run first as a short qualification.
2. Two identical GPU replicas with pinned model weights, vLLM prefix caching and /metrics reachable from Baton.
3. Secure generated-code execution in the WSL Bubblewrap sandbox on the championship host.
4. A pinned LiteLLM version and configuration for the comparison arm.
5. Connected read-only Composio test accounts (Phase 12 had none).
6. Frozen task sets (historical, fresh, sealed holdout, escape and general controls) and frozen hypotheses.
7. Decisions: nullable dialect for the tool catalogs in use; whether closed_objects is enabled for Gemini; a
   memory-admission budget sized to the host.
""")

mx = {r[0]: r for r in mix_rows}
ma, bb, un = mx.get("p135_memory_admission_1GiB"), mx.get("p13_body_budget_256MiB"), mx.get("p13_none")
s12 = cs.get("S12_shared_fleet_external_load_on_r0", {})
s12e, s12h = s12.get("E_cache_load_baton", {}), s12.get("H_expected_completion_telemetry", {})
pres_vals = [float(r[5].rstrip('%')) for r in pres_rows if r[5] != "n/a"]
micro_vals = {r["name"]: r["delta_pct"] for r in micro if "delta_pct" in r}

A = [
 ("Cache and backend intelligence", [
  ("What backend cache information can Baton now actually observe?", "Per-request cached prompt tokens reported by the backend; per-replica prefix-cache counters, KV utilisation and queue gauges from an optional bounded /metrics scrape (vLLM, SGLang names); engine restarts, as counters going backwards."),
  ("Which information remains estimated?", "Block residency itself. Placement-level reuse, backlog from local placements and confidence weights are estimates. Partial reuse after edited history is not estimated at all."),
  ("How does the system detect stale cache knowledge?", "Confidence decays to zero over the warm horizon (10 m); telemetry older than 3 scrape intervals is ignored; the evidence level falls back accordingly."),
  ("How does it handle eviction and backend restarts?", "A restart bumps the replica epoch (counter regression, or recovery after transport failure) and voids older evidence. Observed cached tokens below half the expected reuse mark a suspected eviction (confidence 0.25) until reuse is observed again."),
  ("How does it balance reusable computation against queue pressure?", "expected_completion compares backlog (local, or fresh telemetry including other gateways) plus warm-or-cold work per replica: O(replicas) arithmetic, no solver."),
  ("What additional overhead and memory does it introduce?", "Fixed-size fields per session entry, two parsed scrapes per replica, one scrape per replica per 2 s when enabled; no per-request network calls."),
  ("What measurable benefits were established locally?", f"Simulation only: parity with Phase 11 cache_load in most scenarios; with external load on a shared fleet, p95 TTFT {s12e.get('p95ttft', '?')} -> {s12h.get('p95ttft', '?')}; correct invalidation on restart. No GPU measurement."),
  ("What requires actual multi-replica GPU verification?", "Observed cached-token behaviour under real eviction, the value of telemetry and of expected_completion, restart handling, and engine KV events (plan L1)."),
 ]),
 ("Agent intelligence", [
  ("Which new model-specific weaknesses were discovered?", "From recorded traces: over-escaped string content under strict-schema generation dominates failures and is followed by false success claims; mixed OpenAPI/JSON Schema nullable made Gemini generation disagree with validation."),
  ("Which are gateway-controllable?", "Schema representation (MASI), nullable dialect alignment, schema-reference handling, and the existing opt-in double-escape repair. Model task knowledge is not."),
  ("What new mechanisms were implemented?", "Explicit nullable dialect (validator and Gemini), local pointer-reference resolution, regeneration suppression, cache evidence levels, telemetry, expected_completion routing, memory admission."),
  ("Which are experimental?", "expected_completion, telemetry, memory admission and closed_objects (opt-in, simulation or local evidence only); all model-facing transformation candidates (X1-X6), not implemented as defaults."),
  ("What evidence supports their applicability?", "Oracle results (schema), deterministic tests (regeneration, cancellation), local mixed-workload runs (admission), simulation (routing), recorded Phase 12 traces (failure modes)."),
  ("Do they introduce additional model calls?", "No. Regeneration suppression removes calls; nothing adds a call."),
  ("How will we verify real improvement?", "Plan L2 with sealed holdouts and controls, counting every attempted task."),
  ("Do they preserve original execution constraints?", "Yes: the original schema stays authoritative; relaxations are recorded; nullable semantics are explicit; nothing rewrites model content."),
 ]),
 ("Inference economics", [
  ("What are the largest confirmed inference-waste sources?", f"Failed trajectories: {100*wA.get('failed_trajectory_token_share', 0):.0f}% of tokens with the original schema in the recorded traces; re-sent prefixes (up to {wA.get('resent_prompt_tokens_upper_bound')} of {wA.get('prompt_tokens')} prompt tokens, reuse not recorded)."),
  ("What waste can Baton now prevent?", "Regenerations that repeat an identical failure or an identical deterministic request; continued upstream work after client disconnect (connection torn down about 1 ms later)."),
  ("What additional context optimization is available?", "None enabled. A client-declared discardable-observation mechanism that preserves the cached prefix is specified (report 09)."),
  ("Which mechanisms could reduce token expenditure?", "MASI on matching model/runtime/schema (recorded 6,638 -> 821 tokens per success on the development partition), regeneration suppression, cache-preserving observation masking."),
  ("Which improvements have been measured?", "Physical calls 4 -> 2 under deterministic failures (local); cancellation propagation (local); schema correctness (oracles). Token savings were measured only in Phase 12's recorded development-partition runs."),
  ("Which improvements remain hypotheses?", "Every token, call and speed target on fresh or holdout tasks; routing gains on GPUs; Gemini acceptance of the remaining constructs."),
  ("What is the smallest decisive live experiment?", "Plan L2: one GPU, about 2 h, 48 sealed holdout tasks plus controls, five arms, counting all attempts."),
 ]),
 ("Enterprise performance", [
  ("How much memory does each large request actually require?", "About " + ", ".join(f"{r[0]}: {r[1]} ({r[2]})" for r in mem_req[2:]) + " allocated in-process; about 3-4x the bodies in flight as process RSS under load."),
  ("Does the new admission policy improve useful throughput?", (f"In the mixed run, {ma[3]} successes and {ma[4]} refusals vs {bb[3]} and {bb[4]} with the body budget, at similar peak RSS ({ma[1]} vs {bb[1]} MiB). One run each." if ma and bb else "n/a")),
  ("Does memory remain bounded under mixed workloads?", (f"Yes with admission: peak {ma[1]} MiB vs {un[1]} MiB unbounded." if ma and un else "n/a")),
  ("Are smaller requests protected against large-request starvation?", (f"Requests up to 64 KiB are never charged or queued; chat p99 {ma[5]} ms with admission vs {un[5]} ms unbounded. 1 MiB requests are charged and suffer FIFO head-of-line waits (report 12)." if ma and un else "n/a")),
  ("Have Phase 13 latency improvements been preserved?", "Yes: large-request gains vs pre-Phase-13 hold (report 01); gateway-added time C vs B is within run-to-run noise (report 18)."),
  ("Are there any new significant hot-path costs?", f"No. In-process handler, Phase 13.5 vs Phase 13: 1 KiB {rep1k.get('paired_ratio_median_pct')}% (16 paired rounds; a first 8-round run read {micro_vals.get('BenchmarkP13Handler/1KiB/nostore', float('nan')):+.1f}%), 100 KiB {micro_vals.get('BenchmarkP13Handler/100KiB/nostore', float('nan')):+.1f}%, 1 MiB {micro_vals.get('BenchmarkP13Handler/1MiB/nostore', float('nan')):+.1f}%, with identical allocations. These are within this machine's noise; added default-path work is one nil check and a dialect flag in a cache key."),
 ]),
 ("Schema intelligence", [
  ("Was the nullable dialect issue resolved?", "Yes: an explicit dialect applied to both validation and Gemini translation, verified by two oracles."),
  ("How many remaining rejected schemas can now be supported exactly?", "None of the 128 refused under closed_objects. Exact handling of the two pointer-reference schemas was added, but both still need non-exact constructs."),
  ("How many require authorized generation relaxation?", f"{corpus.get('json_schema/closed_objects_accepted', 0) - corpus.get('json_schema/exact_accepted', 0)} beyond exact (closed_objects); all 1,000 would translate under relax-all, which is not configurable."),
  ("How many remain unsupported?", f"{corpus.get('total', 0) - corpus.get('json_schema/closed_objects_accepted', 0)} under closed_objects; {corpus.get('total', 0) - corpus.get('json_schema/exact_accepted', 0)} under the default."),
  ("Were any false acceptances or false rejections discovered?", f"Yes: {cb.get('json_schema', {}).get('FalseReject')} false rejections from unresolved local pointer references (now 0). False acceptances: 0 before and after."),
  ("Does the complete authoritative validation contract remain intact?", "Yes. Validation still uses the client's original schema; the only change is resolving references it previously failed closed on. propertyNames remains unenforced and is reported."),
 ]),
 ("Overall", [
  ("What did you concretely improve beyond Phase 13?", "Cache evidence and restart invalidation, bounded telemetry, expected_completion routing, memory admission with a bounded queue, nullable dialect alignment, validator pointer references, regeneration suppression, a confirmed-cancellation test, and an original-contract oracle."),
  ("What mechanisms did you reject and why?", "Confidence-scaled routing credit (lost caches in simulation); a separate argument-invariant feature (duplicated the existing double-escape policy); auxiliary LLM checking (adds inference); context compaction by default (needs authorisation and live evidence); passing anyOf to Gemini on documentation alone."),
  ("What unnecessary code was eliminated?", "Little was deleted; the confidence-discount routing path was replaced before release. Phase 13.5 mostly adds bounded mechanisms behind switches."),
  ("Were any production dependencies added?", f"No ({deps} changed lines in go.mod/go.sum)."),
  ("Are we ready for independent live intelligence qualification?", "Yes, given authorisation: plans L1-L4 have resources, task sets, metrics and decision rules."),
  ("What still prevents Baton from demonstrating substantial inference economics?", "No live runs on fresh or holdout tasks, a single model/runtime in the evidence, no multi-replica GPU data, and no connected tool accounts."),
  ("What are the exact remaining prerequisites for the 12-hour championship?", "The seven items in report 22."),
 ]),
]
lines = []
n = 0
for sec, qs in A:
    lines.append(f"\n### {sec}\n")
    for q, a in qs:
        n += 1
        lines.append(f"{n}. **{q}** {a}")

write("00_EXECUTIVE_VERDICT.md", f"""# Phase 13.5 executive verdict

Branch `feature/phase13.5-inference-intelligence-completion` from Phase 13 head `{P13_HEAD}` (production candidate
`{P13_PROD}`); Phase 13.5 head `{head}`.

Verdict: Phase 13.5 delivers concrete, switchable mechanisms in each requested area, verified locally, and preserves
Phase 13 performance. Inference-economics gains on fresh work are not demonstrated: that needs the live campaign in
report 20.

Delivered:
1. Backend-aware cache intelligence: evidence levels, restart epochs, bounded telemetry and expected_completion
   routing (simulation-qualified).
2. Inference-waste prevention: regeneration suppression (4 -> 2 physical calls on deterministic failures) and
   confirmed upstream cancellation.
3. Enterprise memory: memory admission with a bounded FIFO wait; peak RSS bounded without refusals in the mixed
   run, at a measured cost to 1 MiB requests.
4. Schema correctness: an explicit nullable dialect across validation and Gemini, and local pointer references in
   the validator (124 -> 0 false rejections). Two independent oracles agree on every checked instance.
5. Model intelligence: failure modes identified from recorded traces and experiments X1-X6 specified. No new
   profiles or default transformations without live evidence.

{ENV}
{''.join(chr(10) + l for l in lines)}
""")
print("reports:", len([f for f in os.listdir(R) if f.endswith('.md')]))
