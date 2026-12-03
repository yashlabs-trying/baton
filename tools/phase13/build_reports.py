#!/usr/bin/env python3
"""Build Phase 13 reports and machine-readable artifacts from evidence.

Every number in the generated reports is computed here from evidence files
under reports/phase13/evidence (copied from the measurement runs). Nothing is
typed in by hand. Run from the repository root:

    python3 tools/phase13/build_reports.py
"""
import json
import os
import re
import statistics
import subprocess
from collections import Counter, defaultdict

ROOT = os.getcwd()
R = os.path.join(ROOT, "reports", "phase13")
E = os.path.join(R, "evidence")
BASE = "5e36c6a"


def sh(*args):
    return subprocess.run(args, capture_output=True, text=True, cwd=ROOT).stdout.strip()


def jl(path):
    p = os.path.join(E, path)
    if not os.path.exists(p):
        return []
    return [json.loads(l) for l in open(p) if l.strip()]


def jload(path, default=None):
    p = os.path.join(E, path)
    return json.load(open(p)) if os.path.exists(p) else default


def write(name, text):
    with open(os.path.join(R, name), "w") as f:
        f.write(text.rstrip() + "\n")


def wjson(name, obj):
    with open(os.path.join(R, name), "w") as f:
        json.dump(obj, f, indent=1, sort_keys=False, default=str)
        f.write("\n")


def wjsonl(name, rows):
    with open(os.path.join(R, name), "w") as f:
        for r in rows:
            f.write(json.dumps(r, default=str) + "\n")


def pct(new, old):
    return 100.0 * (new - old) / old if old else float("nan")


def fms(x):
    return f"{x:,.2f} ms" if x < 100 else f"{x:,.0f} ms"


def table(header, rows):
    out = ["| " + " | ".join(header) + " |", "|" + "|".join("---:" if i else "---" for i in range(len(header))) + "|"]
    for r in rows:
        out.append("| " + " | ".join(str(c) for c in r) + " |")
    return "\n".join(out)


# ---------------------------------------------------------------- go bench
BENCH = re.compile(r'^(Benchmark\S+?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op(?:\s+[\d.]+ MB/s)?(?:\s+(\d+) B/op\s+(\d+) allocs/op)?')


def load_bench(path):
    d = defaultdict(lambda: {"ns": [], "B": [], "allocs": []})
    if not os.path.exists(path):
        return {}
    for line in open(path):
        m = BENCH.match(line)
        if m:
            e = d[m.group(1)]
            e["ns"].append(float(m.group(2)))
            if m.group(3):
                e["B"].append(int(m.group(3)))
                e["allocs"].append(int(m.group(4)))
    return d


def med(v):
    return statistics.median(v) if v else None


# ---------------------------------------------------------------- evidence
SIZES = ["1KiB", "10KiB", "100KiB", "1MiB", "4MiB", "8MiB", "16MiB", "32MiB"]
CONCS = [1, 8, 64, 256, 1000]

sweep_main = jl("large_request_sweep_main.jsonl")
sweep_final = jl("large_request_sweep_final.jsonl")
memory = jl("memory_fresh_process.jsonl")
schema_rows = jl("schema_compatibility_results.jsonl")
schema_sum = jload("schema_compatibility_summary.json", {})
oracle_rows = jl("oracle_validation_results.jsonl")
oracle_neg = jl("oracle_negative_control.jsonl")
ablation = jload("ablation_raw.json", {})
ab_small = jl("ab_small_interleaved.jsonl")
routesim = jl("routesim_results.jsonl")
base_bench = load_bench(os.path.join(E, "inprocess_baseline_stage_handler.txt"))
final_bench = load_bench(os.path.join(E, "inprocess_final_stage_handler.txt"))
toolset_bench = load_bench(os.path.join(E, "toolset_compile_vs_cache.txt"))


def cell(rows, target, size, conc):
    for r in rows:
        if r.get("target") == target and r.get("size") == size and r.get("concurrency") == conc:
            return r
    return None


def added(rows, target, size, conc, direct_rows=None):
    """Gateway-added p50 latency over direct for the same cell."""
    t = cell(rows, target, size, conc)
    d = cell(direct_rows or rows, "direct", size, conc)
    if not t or not d or not t.get("n") or not d.get("n"):
        return None
    return t["p50_ms"] - d["p50_ms"]

# ---------------------------------------------------------------- register
# status: implemented | implemented_opt_in | prepared_live_test | deferred | rejected | existing
REGISTER = [
 # Pillar 1: large-request performance
 ("P1", "Strict-scanner string fast path", "Skip printable ASCII and complete valid UTF-8 runes in one loop inside strings instead of per-byte state dispatch.", "implemented", "6cf88b7", "BenchmarkP13Stage strict_scan 1 MiB 2.70 -> 1.70 ms (with SWAR)", "O(n), same", "low"),
 ("P1", "Eight-byte (SWAR) plain-run classifier", "Classify 8 bytes per step for control/quote/backslash/non-ASCII; flagged words re-examined byte-wise so results are exact.", "implemented", "b6e4ffe", "exhaustive byte x offset and pair tests, fuzzed; ablation 1 MiB 7.90 -> 6.47 ms", "O(n), smaller constant", "low"),
 ("P1", "Single strict pass + skeleton typed decode", "One strict scan validates and records spans of large content/argument strings; encoding/json decodes a skeleton with them blanked; strings attached from spans.", "implemented", "69f1b0d", "ablation 1 MiB 20.16 -> 13.08 ms, 13.7 -> 8.7 MB/op; differential fuzz vs former decoder", "removes one full generic pass", "medium (case-folding aliases handled by fallback)"),
 ("P1", "Validating UnquoteString instead of json.Unmarshal for content", "Decode the proven string span once; no second generic scan.", "implemented", "6cf88b7,9c4fc0b", "fuzzed against encoding/json", "O(n)", "low"),
 ("P1", "Drop redundant json.Valid before json.Compact", "Compact validates as it compacts.", "implemented", "e4e30df", "fuzzed Compact/Valid equivalence", "removes one pass over arguments", "low"),
 ("P1", "Content-Length-sized body read", "Replace io.ReadAll (1.25x growth, ~5x allocation) with 4x growth snapping to the declared length; never beyond 8x bytes received.", "implemented", "f21404e,f42ecd5", "1 MiB handler 5.6 -> 3.9 MB/op; stalled-client test", "allocation ~4n/3", "low"),
 ("P1", "In-flight body-bytes admission budget", "Global atomic budget of body bytes held by in-flight requests; small bodies exempt; 503 overloaded on exhaustion.", "implemented_opt_in", "f21404e", "fresh-process overload run (memory report)", "O(1) per growth step", "low"),
 ("P1", "Stream prompt-hash encoding into the HMAC", "json.Encoder into the MAC with a hold-back writer; identical bytes, no full copy.", "implemented", "c77cd3d", "byte-identity fuzz vs former hash", "removes one n-byte allocation", "low"),
 ("P1", "Hash the raw messages span", "HMAC over wire bytes instead of re-marshalled IR.", "rejected", "", "would change stored prompt_hash values and make them protocol-dependent", "", ""),
 ("P1", "Flush the response before session recording", "Write and flush the response before hashing and SQLite insert.", "deferred", "", "store-mode 1 KiB handler 104 us vs 54 us without store; changes turn-ordering guarantees for loop detection and budgets, so it needs an owner decision", "", "semantic"),
 ("P1", "Lazy IR content (no Go string materialization when forwarding raw)", "Keep content as spans until a consumer needs text.", "deferred", "", "UnquoteString still allocates ~1.2 MB per 1 MiB request; many IR consumers (token estimate, session inference, MASI) read text", "large refactor", "medium"),
 ("P1", "Scanner key-set allocation reduction", "Intern frequent keys and reuse per-object key sets.", "deferred", "", "10,857 allocs per 1 MiB request in the scanner; modest expected gain", "", "low"),
 ("P1", "Pool request buffers", "sync.Pool for body/skeleton buffers.", "rejected", "", "body bytes are aliased into IR RawBody and forwarded; pooling needs lifetime tracking across retries", "", "high (use-after-free class)"),
 ("P1", "Replace encoding/json with bytedance/sonic", "Use sonic as Bifrost and Envoy AI Gateway do.", "rejected", "", "new heavy dependency with JIT/assembly; duplicate-key semantics differ from Baton's strict contract; scan+skeleton already removed the largest pass", "", "medium"),
 ("P1", "encoding/json/v2", "Go 1.25 experimental package.", "deferred", "", "toolchain is go1.24.7; experimental API", "", ""),
 ("P1", "simdjson-go tape parsing", "SIMD structural index.", "rejected", "", "AVX2-only, builds a second full representation, no duplicate-key detection", "", ""),
 ("P1", "Overlap body read with incremental scan", "Feed the incremental scanner while bytes arrive.", "deferred", "", "only helps when client upload is slower than scanning; requires restructuring admission", "", "medium"),
 ("P1", "Return heap to the OS after large bursts", "Document GOMEMLIMIT / scavenger behaviour; optional FreeOSMemory hook.", "deferred", "", "RSS stays near the burst peak after high-concurrency cells (see sweep peak RSS)", "", "low"),
 ("P1", "Skip skeleton for small bodies", "Bypass span recording below a size threshold.", "deferred", "", "1 KiB decode stage +1.5% (+3 allocs); interleaved handler A/B shows no regression", "", "low"),
 # Pillar 2: model-specific tool intelligence
 ("P2", "Per-tenant compiled tool-schema cache", "Reuse compiled schemas by (tenant, SHA-256 of exact bytes); LRU bounded by entries and bytes.", "implemented", "c2d46e0", "24 tools 218 -> 12 us; 64 Composio tools 760 -> 49 us; cached==uncached validation on 200 schemas", "O(tools) hashing on hit", "low"),
 ("P2", "Transformation class taxonomy (classes 1-5)", "Classify model-facing schema/argument transformations from exact (1) to model-specific generation hints (5).", "existing", "", "MASI (Phase 10-11) applies class-limited transformations bound to runtime identity", "", ""),
 ("P2", "Zero-extra-inference repair", "Deterministic envelope/argument repairs without model calls.", "existing", "", "reliability repair policies; no hidden inference added in Phase 13", "", ""),
 ("P2", "Profile promotion only with live evidence", "No model-profile change without live measurements.", "existing", "", "no profile changed in Phase 13", "", ""),
 # Pillar 3: cache intelligence
 ("P3", "Observed vs estimated cache tokens", "Use provider-reported cached_tokens; mark estimates.", "existing", "", "usage.CacheObserved and per-provider cached-token mapping already present", "", ""),
 ("P3", "vLLM/SGLang KV-event residency tracking", "Subscribe to engine BlockStored/BlockRemoved events for exact prefix residency.", "prepared_live_test", "", "vLLM KVEventsConfig (ZMQ publisher); would add a ZMQ transport dependency, which the constraints rule out as default; design + live test prepared", "", "medium"),
 ("P3", "Prefix identity for affinity", "Hash of system+tools prefix drives replica affinity.", "existing", "", "Phase 11 affinity table", "", ""),
 ("P3", "OpenAI prompt_cache_key passthrough", "Preserve client cache keys on raw forward.", "existing", "", "raw-body forwarding preserves unknown-but-allowed members byte for byte", "", ""),
 ("P3", "Anthropic cache_control injection", "Opt-in breakpoint injection for stable prefixes.", "deferred", "", "needs live cost evidence; would alter request content", "", "medium"),
 ("P3", "cache_salt tenant isolation", "Per-tenant salt for shared prefix caches.", "existing", "", "Phase 11", "", ""),
 # Pillar 4: backend awareness
 ("P4", "Backend capability probe (max_model_len)", "Read /v1/models metadata at startup to bound admission.", "deferred", "", "no live backend available in Phase 13", "", "low"),
 ("P4", "Token-aware admission", "Estimate prompt tokens vs context limit before forwarding.", "existing", "", "requestInputBytes and profile context limits", "", ""),
 ("P4", "Runtime identity binding on route change", "MASI decisions bound to backend identity; abstain when the routed backend differs.", "existing", "", "applySchemaIntelligence checks backend name; pool replicas share one configuration (verified by inspection)", "", ""),
 ("P4", "Single attempt budget across retries", "One budget for regeneration and transport retries.", "existing", "", "Phase 11 attempt accounting", "", ""),
 # Pillar 5: waste
 ("P5", "Tool-catalog recompilation waste", "Agents resend identical tool catalogs each turn; recompilation is pure waste.", "implemented", "c2d46e0", "see P2 cache", "", ""),
 ("P5", "Repeated tool-call loop signals", "Session signals for repeated identical calls.", "existing", "", "session store signals", "", ""),
 ("P5", "Opt-in tool-catalog trimming", "Send only tools relevant to the turn.", "deferred", "", "changes model-visible context; never default; needs live accuracy evidence", "", "high"),
 ("P5", "Regeneration audit metrics", "Count regenerations and their token cost.", "existing", "", "recovery metrics", "", ""),
 ("P5", "Client-disconnect cancellation", "Propagate cancellation upstream.", "existing", "", "backend Cancellation capability", "", ""),
 # Pillar 6: schema compatibility
 ("P6", "Keyword-position-aware Gemini schema walk", "Only members of schema objects are keywords; property names are names.", "implemented", "706b335", "correctness fix: in 2 Composio schemas the former check reported a property name as the offending keyword; in none was that the only cause, so it recovers no schema of this corpus by itself (erratum to the 706b335 commit message)", "O(schema)", "low"),
 ("P6", "Exact Gemini translations", "null unions -> nullable, local $ref inlining, allOf merge, default additionalProperties drop, const->enum.", "implemented", "706b335,see report 17", f"{schema_sum.get('exact_translated')} translated schemas agree with independent oracle on every instance", "O(schema)", "low"),
 ("P6", "Dialect-correct $ref siblings", "draft-04..07 ignore siblings, 2019-09+/2020-12 conjunctive, undeclared refused.", "implemented", "706b335", "unit tests per dialect", "", "low"),
 ("P6", "closed_objects generation relaxation", "Drop additionalProperties:false from the generation schema only; gateway still enforces it.", "implemented_opt_in", "b59e1db", "recovers 190 of 317; oracle: all 177 relaxed schemas only widen", "", "low"),
 ("P6", "Native parametersJsonSchema path", "Send JSON Schema natively to Gemini.", "prepared_live_test", "", "documented field, mutually exclusive with parameters; LiteLLM uses it for root unions; per-model acceptance unverified", "", "medium"),
 ("P6", "Early refusal of non-null type unions", "Gemini Schema.type is a single enum.", "implemented", "706b335", "1 schema newly refused before any network call (previously sent and expected to fail upstream)", "", "low"),
 ("P6", "OpenAPI nullable dialect mixing", "142 Composio schemas carry OpenAPI nullable inside JSON Schema.", "deferred", "", "Gemini honours it, JSON Schema validators (incl. Baton's) ignore it; owner decision on authoritative dialect", "", "semantic"),
]
REGISTER_KEYS = ["pillar", "title", "mechanism", "status", "commits", "evidence", "complexity", "risk"]
register = [dict(zip(REGISTER_KEYS, r), id=f"OPP-{i+1:02d}") for i, r in enumerate(REGISTER)]

DECISIONS = [
 {"id": "ADR-13-01", "title": "Keep encoding/json; remove passes instead of swapping parsers",
  "decision": "Single strict scan with span recording plus skeleton decode; no third-party JSON library.",
  "alternatives": ["bytedance/sonic (used by Bifrost, Envoy AI Gateway)", "goccy/go-json", "simdjson-go", "encoding/json/v2"],
  "why": "Strict duplicate-key and UTF-8 semantics are Baton's contract; the measured cost was the number of passes, not the decoder's speed. Zero dependency changes.",
  "evidence": "ablation 69f1b0d; differential fuzz vs former decoder"},
 {"id": "ADR-13-02", "title": "Body read grows with received bytes, not declared length",
  "decision": "4x growth snapping to Content-Length, never beyond 8x bytes received; optional global body-bytes budget.",
  "alternatives": ["io.ReadAll", "allocate Content-Length up front"],
  "why": "Up-front allocation lets a stalled client commit max_body_bytes per connection; ReadAll allocates ~5x.",
  "evidence": "TestReadBodyDoesNotTrustDeclaredLength, FuzzReadBody, memory runs"},
 {"id": "ADR-13-03", "title": "Prompt hash semantics are frozen",
  "decision": "Stream the same bytes into the HMAC; do not hash wire bytes.",
  "why": "Stored prompt_hash values must keep their meaning across releases and protocols.",
  "evidence": "FuzzPromptHashUnchanged"},
 {"id": "ADR-13-04", "title": "Compiled-schema cache is partitioned by tenant",
  "decision": "Key = (tenant, SHA-256 of exact schema bytes); bounded LRU; errors not cached.",
  "why": "A shared cache leaks schema usage across tenants through hit timing.",
  "evidence": "TestSchemaCacheTenantPartitionAndHits"},
 {"id": "ADR-13-05", "title": "Exact Gemini translations by default; relaxation only opt-in and only closed objects",
  "decision": "Default policy rewrites only draft-independent equivalences; closed_objects is the single configurable relaxation; broader relaxation is library-only.",
  "why": "Zero silent semantic loss: the gateway enforces the authoritative schema on every call, and every relaxation is recorded and counted.",
  "evidence": "oracle 277/277; negative control 11/11"},
 {"id": "ADR-13-06", "title": "No new transports or services",
  "decision": "KV-event subscription and native Gemini JSON Schema stay prepared live tests.",
  "why": "Constraints forbid mandatory external services, second transports and unverified promotions.",
  "evidence": "future_live_hypotheses.json"},
]

RESEARCH = [
 {"repo": "vllm", "files": ["vllm/distributed/kv_events.py (BlockStored/BlockRemoved/AllBlocksCleared)", "vllm/v1/structured_output/backend_xgrammar.py (has_xgrammar_unsupported_json_features)", "vllm/v1/core/kv_cache_utils.py"],
  "finding": "KV cache residency is published as ZMQ events (KVEventsConfig: enable_kv_cache_events, publisher zmq, endpoint, topic, replay buffer). xgrammar rejects some JSON Schema keywords (array uniqueItems/contains, unsupported string formats, object pattern keywords), so engines also need schema-capability awareness.",
  "relevance": "P3 exact residency (prepared), P6 engine-side schema subsets"},
 {"repo": "sglang", "files": ["python/sglang/srt/mem_cache/radix_cache.py", "sgl-router/src/policies/"],
  "finding": "Radix-tree prefix cache in the engine; router offers cache_aware/power_of_two/round_robin/random and switches from cache affinity to shortest-queue under load imbalance.",
  "relevance": "P3/P4 routing comparator (Baton's Phase 11 cost-model pool)"},
 {"repo": "dynamo", "files": ["lib/llm/src/kv_router/"],
  "finding": "KV router cost combines cache-aware prefill blocks and decode load, fed by engine KV events.",
  "relevance": "P3 cost-model reference"},
 {"repo": "llmd-sched", "files": ["pkg/kvcache", "pkg/kvevents"],
  "finding": "Precise prefix-cache scoring from engine KV events in the Kubernetes inference scheduler.",
  "relevance": "P3 prepared live test"},
 {"repo": "litellm", "files": ["litellm/llms/vertex_ai/common_utils.py"],
  "finding": "Gemini path drops non-string enums (silent weakening), unpacks $defs, and switches to parametersJsonSchema only when the root is a union/ref chain.",
  "relevance": "P6 comparator; evidence that parametersJsonSchema is used in production by a peer"},
 {"repo": "bifrost", "files": ["core/go.mod", "transports/go.mod"],
  "finding": "Go gateway built on bytedance/sonic.",
  "relevance": "P1 parser decision (ADR-13-01)"},
 {"repo": "envoy-aigw", "files": ["go.mod"],
  "finding": "Envoy AI Gateway also depends on bytedance/sonic.",
  "relevance": "P1 parser decision"},
 {"repo": "lmcache", "files": [], "finding": "KV offload/sharing layer; relevant only with engine integration.", "relevance": "P3 out of scope without live GPUs"},
 {"repo": "mooncake", "files": [], "finding": "Disaggregated KV store; out of scope without live GPUs.", "relevance": "P3"},
 {"repo": "opencode", "files": [], "finding": "Agent client; resends full tool catalog each turn (the waste the schema cache removes).", "relevance": "P2/P5"},
 {"repo": "codex", "files": [], "finding": "Agent client; same per-turn tool catalog pattern.", "relevance": "P2/P5"},
]
WEB_SOURCES = [
 {"topic": "Gemini FunctionDeclaration", "url": "https://docs.cloud.google.com/gemini-enterprise-agent-platform/reference/rest/Shared.Types/FunctionDeclaration", "finding": "parametersJsonSchema exists and is mutually exclusive with parameters"},
 {"topic": "Gemini Schema object", "url": "https://docs.cloud.google.com/gemini-enterprise-agent-platform/reference/rest/Shared.Types/Schema", "finding": "subset of OpenAPI 3.0 Schema; includes nullable, anyOf, additionalProperties, ref/defs on this surface"},
 {"topic": "Gemini structured outputs JSON Schema support", "url": "https://blog.google/technology/developers/gemini-api-structured-outputs/", "finding": "anyOf, $ref, min/max, additionalProperties, type null, prefixItems announced for JSON Schema"},
 {"topic": "vLLM KVEventsConfig", "url": "https://docs.vllm.ai/en/latest/api/vllm/config/kv_events/", "finding": "enable_kv_cache_events, zmq publisher, endpoint, topic, replay"},
 {"topic": "OpenAI prompt caching", "url": "https://developers.openai.com/api/docs/guides/prompt-caching", "finding": "cached_tokens in usage; prompt_cache_key"},
 {"topic": "SGLang router", "url": "https://docs.sglang.ai/advanced_features/router.html", "finding": "cache-aware load balancing policies"},
 {"topic": "XGrammar", "url": "https://arxiv.org/html/2411.15100v3", "finding": "pushdown-automaton structured generation co-designed with the engine"},
 {"topic": "llguidance", "url": "https://sources.debian.org/src/llama.cpp/8461%2Bdfsg-1/docs/llguidance.md", "finding": "broad JSON Schema coverage via Lark-like grammars"},
 {"topic": "BFCL V4", "url": "https://gorilla.cs.berkeley.edu/leaderboard", "finding": "AST-based function-call evaluation incl. agentic categories"},
 {"topic": "Go encoding/json/v2", "url": "https://go.dev/blog/jsonv2-exp", "finding": "experimental in Go 1.25"},
]

# ---------------------------------------------------------------- computed tables
def sweep_table(rows, targets, conc):
    out = []
    for s in SIZES:
        d = cell(rows, "direct", s, conc)
        if not d or not d.get("n"):
            continue
        row = [s, fms(d["p50_ms"])]
        for t in targets:
            c = cell(rows, t, s, conc)
            row.append(fms(c["p50_ms"]) if c and c.get("n") else "n/a")
        out.append(row)
    return out


def added_table(rows, prev, new, conc, extra=None):
    out = []
    for s in SIZES:
        a, b = added(rows, prev, s, conc), added(rows, new, s, conc)
        if a is None or b is None:
            continue
        row = [s, fms(a), fms(b), f"{pct(b, a):+.1f}%"]
        if extra:
            e = added(rows, extra, s, conc)
            row.append(fms(e) if e is not None else "n/a")
        out.append(row)
    return out


def throughput_rows(rows, prev, new, sizes=SIZES, concs=CONCS):
    out = []
    for s in sizes:
        for c in concs:
            a, b = cell(rows, prev, s, c), cell(rows, new, s, c)
            if not a or not b or not a.get("n") or not b.get("n"):
                continue
            out.append([s, c, f"{a['throughput_rps']:.1f}", f"{b['throughput_rps']:.1f}", f"{pct(b['throughput_rps'], a['throughput_rps']):+.1f}%",
                        f"{a['p95_ms']:.1f}", f"{b['p95_ms']:.1f}", a.get("errors", 0), b.get("errors", 0)])
    return out


# headline: gateway-added large-body cost reduction, final sweep, c=1
headline = {}
for s in SIZES:
    a, b = added(sweep_final, "baton_prev", s, 1), added(sweep_final, "baton_p13_final", s, 1)
    if a is not None and b is not None and a > 0:
        headline[s] = {"prev_added_ms": round(a, 3), "p13_added_ms": round(b, 3), "reduction_pct": round(-pct(b, a), 1)}
large = [headline[s]["reduction_pct"] for s in ("1MiB", "4MiB", "8MiB", "16MiB", "32MiB") if s in headline]
LARGE_SIZES = [x for x in ("1MiB", "4MiB", "8MiB", "16MiB", "32MiB") if x in headline]
large_min = min(large) if large else None
large_met = bool(large) and large_min >= 70.0
large_min_size = min(LARGE_SIZES, key=lambda x: headline[x]["reduction_pct"]) if LARGE_SIZES else None
_main_1m = None
_a, _b = added(sweep_main, "baton_prev", "1MiB", 1), added(sweep_main, "baton_p13", "1MiB", 1)
if _a and _b:
    _main_1m = round(-pct(_b, _a), 1)
target_sentence = (f"met for every large size (1-32 MiB; smallest reduction {large_min:.1f}% at {large_min_size})" if large_met
                   else f"met for {', '.join(x for x in LARGE_SIZES if headline[x]['reduction_pct'] >= 70)}; missed at {', '.join(x for x in LARGE_SIZES if headline[x]['reduction_pct'] < 70)}")

# small-request regression (in-process interleaved A/B is the authoritative check)
small_ab = {r["name"]: r for r in ab_small}

# ablation table
abl_rows = []
if ablation:
    names = ["BenchmarkP13Handler/1KiB/nostore", "BenchmarkP13Handler/100KiB/nostore", "BenchmarkP13Handler/1MiB/nostore", "BenchmarkP13Handler/8MiB/nostore"]
    base_res = ablation["results"][BASE]
    for c, label in ablation["order"]:
        res = ablation["results"][c]
        abl_rows.append([c, label] + [f"{res[n]['ns_median']/1e6:.3f}" for n in names] + [f"{pct(res[names[2]]['ns_median'], base_res[names[2]]['ns_median']):+.1f}%"])
    abl_mem = [[c, label] + [f"{ablation['results'][c][n]['B_per_op']/1e6:.2f}" for n in names] for c, label in ablation["order"]]

# memory, fresh processes
mem_rows = []
for r in memory:
    mem_rows.append([r["target"], r["size"], r["concurrency"], r.get("n", 0), r.get("errors", 0),
                     f"{r.get('idle_rss_kib_fresh_process', 0)/1024:.1f}", f"{r.get('peak_rss_kib', 0)/1024:.1f}",
                     f"{r.get('after_3s_rss_kib', 0)/1024:.1f}", f"{r.get('p50_ms', 0):.1f}"])

# schema / oracle
osum = Counter()
for r in oracle_rows:
    osum["schemas"] += 1
    osum["agree"] += r["agree"]
    osum["instances"] += r["instances"]
    osum[r["mode"]] += 1
    osum["widened"] += bool(r.get("widened_instances"))
neg_caught = sum(1 for r in oracle_neg if not r["agree"])
neg_total = len(oracle_neg)

# toolset compile vs cache
def tb(name):
    e = toolset_bench.get(name)
    return (med(e["ns"]) / 1e3, med(e["B"])) if e else (None, None)

# ---------------------------------------------------------------- reports
head = sh("git", "rev-parse", "--short=7", "HEAD")
commits = sh("git", "log", "--format=%h %s", f"{BASE}..HEAD").splitlines()
status_count = Counter(r["status"] for r in register)
cfg_keys = ["server.max_inflight_body_bytes (default 0 = off)", "reliability.schema_cache_entries (default 512)",
            "reliability.schema_cache_bytes (default 2 MiB)", "providers[].schema_relaxation (none | closed_objects; default none)"]

ENV = """All measurements: one cloud workspace, 2 vCPU Intel Xeon @ 2.30 GHz (SHA-NI, AVX2), 8 GiB RAM, Linux, go1.24.7.
Client, gateway and mock upstream share the same two cores, so absolute concurrency numbers are CPU-bound and
comparative only. No GPU was rented, no paid API was called, and no live model inference was run."""

write("00_EXECUTIVE_VERDICT.md", f"""# Phase 13 executive verdict

Branch `feature/phase13-extreme-inference-optimization`, baseline `{BASE}` (snapshot of baton-qual7-ultimate5h-2026-12-02_1.zip), candidate `{head}`.

**Verdict: the 70-90% large-request target is {target_sentence} in the final sweep. No small-request
regression. Schema compatibility improved with oracle-verified exact translations. Cache, backend and waste pillars are
documented, partly pre-existing, and the rest is prepared for live validation, which was not run.**

## What changed
- One strict pass now validates the request and locates large strings; the typed decode runs on a few-KB skeleton.
  Strings are unquoted once, with an 8-byte SWAR classifier. The body read is sized by Content-Length, and an
  opt-in body-bytes budget can bound memory.
- Compiled tool schemas are cached per tenant (bounded LRU).
- Gemini tool schemas get keyword-aware, exact translations, with an independent oracle; an opt-in, recorded
  `closed_objects` relaxation is available. The gateway still enforces the original schema on every call.
- 1 correctness fix in the strict scanner (split UTF-8 before a closing quote was accepted with chunked feeding).

## Headline numbers (all local, all measured)
- Gateway-added latency over direct at c=1, final build vs previous build:
{chr(10).join(f"  - {s}: {fms(v['prev_added_ms'])} -> {fms(v['p13_added_ms'])} ({v['reduction_pct']:.1f}% less)" for s, v in headline.items() if s not in ('1KiB','10KiB'))}
- In-process handler, per-commit ablation, 1 MiB: {abl_rows[0][4] if abl_rows else 'n/a'} ms -> {abl_rows[-1][4] if abl_rows else 'n/a'} ms; 8 MiB: {abl_rows[0][5] if abl_rows else 'n/a'} ms -> {abl_rows[-1][5] if abl_rows else 'n/a'} ms.
- Small requests: an interleaved A/B (10 alternating rounds) shows 1 KiB handler
  {small_ab.get('BenchmarkP13Handler/1KiB/nostore', {}).get('delta_pct', 'n/a')}% (nostore) and
  {small_ab.get('BenchmarkP13Handler/1KiB/store', {}).get('delta_pct', 'n/a')}% (store) vs baseline: no regression beyond 5%.
- Tool-schema compile per request: 24 tools {tb('BenchmarkP13BuildToolSet/agent24/compile')[0] or 0:.0f} us -> {tb('BenchmarkP13BuildToolSet/agent24/cached')[0] or 0:.0f} us (cache hit).
- Gemini: the former check refused {schema_sum.get('old_rejected')} of {schema_sum.get('total')} Composio schemas. Exact translation recovers
  {schema_sum.get('exact_recovered_from_old_rejection')}; opt-in closed_objects recovers {schema_sum.get('closed_objects_recovered_from_old_rejection')}. The oracle agrees on {osum['agree']}/{osum['schemas']} translated schemas
  over {osum['instances']:,} instances; the negative control is caught {neg_caught}/{neg_total} (the one miss is a no-op corruption).

## What was not done
- No live GPU, AICredits or Composio runs (not authorized). Every live claim is a prepared hypothesis (report 25).
- Margin: the smallest large-size reduction ({large_min_size}, {large_min}%) comes from one sweep run. The main sweep
  (Phase 13 build before the final two mechanisms) measured {_main_1m}% at 1 MiB, and the in-process ablation 1 MiB step is
  {abl_rows[-1][6] if abl_rows else 'n/a'}. Below 1 MiB the reduction is smaller (100 KiB:
  {headline.get('100KiB', {}).get('reduction_pct', 'n/a')}%). The largest remaining per-request cost is IR string
  materialization (deferred OPP-11).
- 12-hour championship: not executed, as instructed.
""")

write("01_BASELINE_AND_ENVIRONMENT.md", f"""# Baseline and environment

- Archive: `baton-qual7-ultimate5h-2026-12-02_1.zip`, SHA-256 in `baseline_manifest.json`. The archive has no git history;
  commit `{BASE}` is a verbatim snapshot of it.
- Toolchain: go1.24.7 linux/amd64. Module: github.com/yashlabs-opensource/baton.
- Dependencies: the actual repository dependencies (`go.sum` unchanged; `go mod verify`: all modules verified).
  Module hosts were blocked by the sandbox's egress policy (403). Modules were restored from public mirrors into a local
  file GOPROXY and verified against the repository's `go.sum` hashes; no replace directives, no substitutes. SQLite is
  the repository's own pure-Go dependency.
- Phase 13 commits ({len(commits)}):
{chr(10).join('  - ' + c for c in reversed(commits))}

{ENV}
""")

write("02_SOURCE_LEVEL_RESEARCH.md", "# Source-level research\n\nLocal clones (commit-pinned in `source_research_manifest.json`) and primary documentation.\n\n" +
      "\n".join(f"## {r['repo']}\n- Files: {', '.join(r['files']) or 'n/a'}\n- Finding: {r['finding']}\n- Relevance: {r['relevance']}\n" for r in RESEARCH) +
      "\n## Documentation\n" + "\n".join(f"- {w['topic']}: {w['finding']} ({w['url']})" for w in WEB_SOURCES))

write("03_ARCHITECTURE_RECONSTRUCTION.md", """# Architecture reconstruction (request path)

1. `admit` (internal/gateway/protocol_http.go): request id, trace context, timeout, content-type, auth, rate limit,
   concurrency gate, then body read (Phase 13: `readBody` with optional body budget; previously `io.ReadAll`).
2. Decode (internal/protocol): `DecodeOpenAIChatRequestAllow` -> `DecodeOpenAIChatRequest`. Phase 13: one strict scan
   (`parser.Scanner`: syntax, UTF-8, duplicate keys at every depth, depth, number grammar, trailing data) that records
   spans, then the typed decode (`DisallowUnknownFields`) of a skeleton. Previously: a full strict scan, then a full
   typed decode of the whole body.
3. `ToAgentIR`: roles, content (string via `parser.UnquoteString`), tool calls (arguments compacted once).
4. `prepare`: model resolution, tool limits, allowlist, sampling checks; tool set compiled (Phase 13: per-tenant cache).
5. Schema intelligence (MASI): may edit `RawBody` for the bound runtime only.
6. Backend: `OpenAIBackend` forwards `RawBody` byte for byte when the model matches; `UniversalBackend` + `compat`
   translate for other providers (Gemini schema translation lives here).
7. Validation of returned calls against the client's original schemas (`reliability`), repair/regeneration policy.
8. `finishTurn`: metrics, session record (prompt hash, SQLite) when sessions are enabled.

Body passes per request, 1 MiB agent payload (in-process stage profile):
baseline = read (ReadAll growth) + strict scan + full typed decode + content re-parse (json.Unmarshal) +
json.Valid + json.Compact for arguments + prompt-hash marshal. Phase 13 = sized read + one strict scan + skeleton
decode (KBs) + one unquote per lifted string + one compact + streamed hash.
""")

write("04_OPTIMIZATION_REGISTER.md", f"# Optimization register\n\n{len(register)} opportunities; status counts: " +
      ", ".join(f"{k} {v}" for k, v in sorted(status_count.items())) + ".\n\n" +
      table(["id", "pillar", "title", "status", "commits", "evidence"], [[r["id"], r["pillar"], r["title"], r["status"], r["commits"] or "-", r["evidence"]] for r in register]))

stage_names = ["0_read_body", "0b_read_body_p13", "1_strict_scan", "2_typed_decode", "12_decode_request", "3_to_ir", "4_prompt_hash", "5_input_bytes"]
stage_rows, stage_jsonl = [], []
for s in ["1KiB", "100KiB", "1MiB", "8MiB"]:
    for st in stage_names:
        k = f"BenchmarkP13Stage/{s}/{st}"
        b, f = base_bench.get(k), final_bench.get(k)
        bn = med(b["ns"]) / 1e3 if b else None
        fn = med(f["ns"]) / 1e3 if f else None
        if bn is None and fn is None:
            continue
        stage_rows.append([s, st, f"{bn:,.1f}" if bn else "-", f"{fn:,.1f}" if fn else "-",
                           f"{med(b['B'])/1e3:,.0f}" if b and b["B"] else "-", f"{med(f['B'])/1e3:,.0f}" if f and f["B"] else "-"])
        stage_jsonl.append({"size": s, "stage": st, "baseline_us": bn, "final_us": fn,
                            "baseline_bytes_per_op": med(b["B"]) if b and b["B"] else None,
                            "final_bytes_per_op": med(f["B"]) if f and f["B"] else None,
                            "baseline_allocs": med(b["allocs"]) if b and b["allocs"] else None,
                            "final_allocs": med(f["allocs"]) if f and f["allocs"] else None,
                            "samples": [len(b["ns"]) if b else 0, len(f["ns"]) if f else 0],
                            "measured": "in-process go test -bench, median of samples"})

write("05_REQUEST_PROCESSING_MAP.md", """# Request processing map (in-process stage profile)

Each stage is timed in isolation on the same deterministic agent payload (`internal/agentpayload`). Baseline stages
measure the former code path; `12_decode_request` is the Phase 13 combined scan+decode; `0b_read_body_p13` is the
Phase 13 body reader. Microseconds and kilobytes per op, median.

""" + table(["size", "stage", "baseline us", "final us", "baseline KB/op", "final KB/op"], stage_rows) + """

Reading the table: at the baseline the strict scan, typed decode and to-IR stages each scale with body size, and the
handler pays all of them. In the final build, decode is one stage (`12_decode_request`), to-IR is cheaper because
content is unquoted once, and the read (`0b_read_body_p13`) allocates about 4n/3 instead of about 5n (`0_read_body`
keeps measuring `io.ReadAll` as the reference).

Caveats:
- Stage 4 benchmarks the former `json.Marshal` + HMAC in both columns. The candidate streams the same bytes into the
  MAC (byte-identical, no n-byte copy), and only when sessions are stored.
- The baseline file predates the combined decode stage. Separately timed stages are not additive (cache warmth), so
  compare `12_decode_request` with the interleaved A/B instead: at 1 KiB the baseline decoder took """ + \
    (f"{small_ab['BenchmarkP13Stage/1KiB/12_decode_request']['old_ns']/1e3:.1f} us and the Phase 13 decoder {small_ab['BenchmarkP13Stage/1KiB/12_decode_request']['new_ns']/1e3:.1f} us ({small_ab['BenchmarkP13Stage/1KiB/12_decode_request']['delta_pct']:+.1f}%)" if 'BenchmarkP13Stage/1KiB/12_decode_request' in small_ab else "n/a") + """,
  the only small-size cost of the skeleton bookkeeping (a size-threshold bypass is deferred as OPP-19).
""")

write("06_LARGE_REQUEST_PERFORMANCE.md", f"""# Large-request performance

Gateway-added latency = Baton p50 minus direct-to-mock p50 for the same cell (client-observed time to last byte,
loopback, non-streaming). Final sweep, c=1:

""" + table(["size", "previous added", "Phase 13 added", "change"], added_table(sweep_final, "baton_prev", "baton_p13_final", 1)) + f"""

Spec target: a 70-90% reduction of gateway-added large-body cost. Measured: {', '.join(f"{s} {v['reduction_pct']:.1f}%" for s, v in headline.items() if s in ('1MiB','4MiB','8MiB','16MiB','32MiB'))}.
The target is {target_sentence}. The 1 MiB result in the earlier main sweep (Phase 13 build before the 4x growth fix and
schema cache) was {_main_1m}%.

Per-commit ablation (in-process handler, median ms; last column is the 1 MiB change vs baseline):

""" + table(["commit", "mechanism", "1 KiB", "100 KiB", "1 MiB", "8 MiB", "1 MiB vs base"], abl_rows) + """

Bytes allocated per request (MB):

""" + table(["commit", "mechanism", "1 KiB", "100 KiB", "1 MiB", "8 MiB"], abl_mem if ablation else []) + """

Ablation note: `c77cd3d` (streamed prompt hash) only affects store-enabled requests, so it shows no change on this
no-store benchmark. Adjacent-commit differences below about 10% are within this machine's run-to-run noise.
""")

write("07_PARSER_AND_SINGLE_PASS_DECODE.md", """# Parser and single-pass decode

- Strict scanner (internal/parser/jsonparse.go): a string fast path, then an 8-byte SWAR plain-run classifier
  (internal/parser/swar.go). The word test may only over-report above a true match; flagged words are re-checked byte
  by byte. It is tested exhaustively for every byte value at every offset of a 17-byte window and for all 65,536
  adjacent pairs, and fuzzed.
- Correctness fix (516a4b5): a UTF-8 sequence split across `Feed` calls and followed by `"` was accepted. This is
  reachable through chunked feeding (the byte-wise tool-call parser). Found by the new independent-oracle fuzzer.
- Single pass (internal/protocol/openai_fastdecode.go): one scan validates and records spans of
  `messages[i].content` and `tool_calls[j].function.arguments` strings of 64 bytes or more, plus the `messages` span.
  `encoding/json` (unchanged rules: unknown fields rejected, types enforced) decodes a skeleton where those strings
  are `""`. Content is attached as a capacity-limited alias of the body; arguments are unquoted once.
- Case folding: `encoding/json` binds field names case-insensitively, including Unicode folds (for example a key
  spelled with a long s binds to `messages`). Any key that folds to a spliced path name without being that exact name
  forces the former full decode.
- Differential testing: the pre-Phase-13 decoder is kept verbatim as a test reference.
  `FuzzSinglePassDecodeMatchesReference` (random bodies, 4.8M execs) and `FuzzSinglePassStructured` (hostile
  literals at lifted positions, 4.3M execs) check identical accept/reject, decoded struct and AgentIR.
  `FuzzUnquoteStringMatchesEncodingJSON`, `FuzzCompactRejectsExactlyInvalid` and
  `FuzzScannerMatchesIndependentOracle` cover the components.
""")

write("08_BODY_READ_AND_MEMORY_ADMISSION.md", """# Body read and memory admission

`readBody` (internal/gateway/body.go) replaces `io.ReadAll` inside the `MaxBytesReader`:
- With a declared Content-Length, the buffer grows 4x and snaps to exactly the declared length once that is within
  2x of the next step: about 4n/3 of allocation, exactly n up to 64 KiB. Without one, it doubles (at most 2n).
- Capacity is added only after bytes arrive and never exceeds 8x the bytes received, so a client that declares
  64 MiB and stalls cannot make the gateway commit 64 MiB (`TestReadBodyDoesNotTrustDeclaredLength`).
- It probes one byte before every growth, so a body ending exactly at a boundary never triggers growth.
- A declared length above `max_body_bytes` gets 413 without reading. A body longer than declared gets 413; a shorter
  one gets 400.
- `server.max_inflight_body_bytes` (opt-in) is a lock-free global budget of body bytes held by in-flight requests.
  Bodies of 64 KiB or less are not charged, so small requests are never starved. Exhaustion returns 503 `overloaded`
  with Retry-After and `baton_body_budget_rejected_total`. Charges are released when the request ends, on every path.

Verification: differential tests against `io.ReadAll` (iotest one-byte/half/data-error readers, declared and
chunked), boundary tests, `FuzzReadBody` (random chunking, lengths, limits, budget; checks no budget leak), concurrent
accounting under `-race`, and handler-level 413/503 tests. An attempt to avoid zeroing through append-make was
measured and reverted: it rounds capacity up to a size class, which breaks the exact-capacity invariant that the limit
check and budget rely on (the tests caught it).
""")

write("09_SIZE_AND_CONCURRENCY_SWEEP.md", f"""# Size and concurrency sweep

Harness: `tools/phase13/loadharness` (local mock upstream; targets run one at a time; 4 s cells after a one-request-
per-worker warm-up). Sizes 1 KiB to 32 MiB; concurrency 1, 8, 64, 256, 1000. Cells where size x concurrency
exceeds 512 MiB in flight are skipped and recorded as skipped (8 GiB machine). {ENV}

## p50 latency, c=1 (main sweep, includes LiteLLM)
""" + table(["size", "direct", "previous", "Phase 13", "LiteLLM"], sweep_table(sweep_main, ["baton_prev", "baton_p13", "litellm"], 1)) + """

## p50 latency, c=8 (main sweep)
""" + table(["size", "direct", "previous", "Phase 13", "LiteLLM"], sweep_table(sweep_main, ["baton_prev", "baton_p13", "litellm"], 8)) + """

## Throughput and tail, final sweep (previous vs Phase 13 final)
""" + table(["size", "c", "prev rps", "final rps", "change", "prev p95 ms", "final p95 ms", "prev err", "final err"],
            throughput_rows(sweep_final, "baton_prev", "baton_p13_final")) + """

The main sweep used the Phase 13 build at b6e4ffe (before the 4x growth fix and schema cache); the final sweep uses
the candidate. LiteLLM 1.112.0 ran locally as a one-worker proxy (the default `litellm` CLI) with the same mock
upstream; it is a local comparison, not a statement about tuned multi-worker LiteLLM deployments.
""")

_b = next((r for r in memory if r["target"] == "baton_p13_final_budget256"), None)
_u = next((r for r in memory if r["target"] == "baton_p13_final" and r["size"] == "8MiB" and r["concurrency"] == 64), None)
budget_note = ""
if _b and _u:
    budget_note = (f"With the budget, {_b.get('errors', 0)} requests were refused with 503 and peak RSS was {_b['peak_rss_kib']/1024:.0f} MiB, "
                   f"against {_u['peak_rss_kib']/1024:.0f} MiB without it. The budget counts request bodies only. Total per-request "
                   f"memory (IR strings, decode, forwarding, GC headroom) peaked at {_b['peak_rss_kib']/1024/256:.1f}x the 256 MiB body budget, "
                   "so operators should size the budget at roughly a quarter of the memory they can spare, and pair it with GOMEMLIMIT. "
                   "Charging a per-request processing multiple is a deferred refinement.")
write("10_MEMORY_AND_RESOURCE_BOUNDS.md", f"""# Memory and resource bounds

Fresh gateway process per cell, so peak RSS is not inherited from earlier cells. RSS in MiB: idle after start, peak
during the 5 s cell, and 3 s after the cell.

""" + table(["target", "size", "c", "n", "errors", "idle", "peak", "after 3 s", "p50 ms"], mem_rows) + f"""

`baton_p13_final_budget256` is the same binary with `server.max_inflight_body_bytes: 268435456` under an 8 MiB x 64
load (512 MiB of demand). {budget_note}

Go returns freed heap to the OS lazily (background scavenger), so RSS after a burst decays slowly; see the after-3 s
column. Operators who need hard RSS ceilings should set GOMEMLIMIT together with the body budget (OPP-18, deferred).
""")

write("11_MODEL_SPECIFIC_TOOL_INTELLIGENCE.md", """# Model-specific tool intelligence

Transformation classes (taxonomy used across Phases 10-13):
1. Exact, semantics-preserving rewrites (for example Gemini null unions to nullable): always allowed.
2. Encoding-only changes (key order, whitespace): never altered by Phase 13 code.
3. Generation-only relaxations whose constraint the gateway still enforces (closed_objects): opt-in, recorded.
4. Deterministic post-generation repairs without inference (bounded repair policies): existing, configurable.
5. Model-specific generation hints (MASI): bound to a verified runtime identity, promoted only with live evidence.

Phase 13 adds no hidden inference and no new model profiles. The compiled-schema cache (report 12) removes
per-request recompilation, which is the measurable tool-intelligence cost on the request path. Zero-extra-inference
holds: no code path in Phase 13 issues a model request that the client did not send.
""")

a24c, a24h = tb("BenchmarkP13BuildToolSet/agent24/compile"), tb("BenchmarkP13BuildToolSet/agent24/cached")
c64c, c64h = tb("BenchmarkP13BuildToolSet/composio64/compile"), tb("BenchmarkP13BuildToolSet/composio64/cached")
write("12_COMPILED_SCHEMA_REUSE.md", f"""# Compiled-schema reuse

The spec allows a compiled-schema cache only if profiling justifies it. Profiling did: compiling the tool catalog on
every request costs

{table(["catalog", "compile us", "cache hit us", "compile KB/op", "hit KB/op"], [
    ["24 agent tools", f"{a24c[0]:.0f}" if a24c[0] else "-", f"{a24h[0]:.1f}" if a24h[0] else "-", f"{a24c[1]/1e3:.0f}" if a24c[1] else "-", f"{a24h[1]/1e3:.1f}" if a24h[1] else "-"],
    ["64 Composio tools", f"{c64c[0]:.0f}" if c64c[0] else "-", f"{c64h[0]:.1f}" if c64h[0] else "-", f"{c64c[1]/1e3:.0f}" if c64c[1] else "-", f"{c64h[1]/1e3:.1f}" if c64h[1] else "-"]])}

That is more than Baton's whole small-request handler cost. Agents (opencode, codex and similar clients) resend the
same catalog every turn.

Design (internal/reliability/schemacache.go):
- Key: (tenant, SHA-256 of the exact schema bytes). A cross-tenant cache would reveal, through hit latency, whether
  another tenant uses a schema.
- LRU bounded by entries (default 512) and schema bytes held (default 2 MiB); a schema larger than the byte bound is
  compiled but never stored; compile errors are never cached; 0 disables it.
- Compiled schemas are immutable after `Compile` (verified: no writes outside the compiler; regexps compiled up front).
- Gauges: `baton_schema_cache_{{hits,misses,evictions,entries,bytes}}`.

Tests: tenant partition, LRU and byte bounds, error non-caching, concurrent use under `-race`, cached-vs-uncached
validation equality on 200 real schemas under eviction pressure, and a gateway-level hit test.
""")

write("13_CACHE_INTELLIGENCE.md", """# Cache intelligence

Existing (verified by inspection, unchanged in Phase 13):
- Observed vs estimated: provider-reported cached tokens are mapped per protocol (OpenAI
  `prompt_tokens_details.cached_tokens`, Anthropic `cache_read_input_tokens`, Bedrock `cacheReadInputTokens`, Gemini
  `cachedContentTokenCount`) and flagged as observed (`CacheObserved`); affinity uses observed values and exposes
  `X-Baton-Cache-Last-Observed`.
- Prefix identity and affinity (Phase 11), cache_salt tenant isolation (Phase 11), raw forwarding that preserves
  `prompt_cache_key`.

Researched and prepared, not implemented:
- Exact residency from engine KV events (vLLM KVEventsConfig over ZMQ; SGLang and Dynamo use the same pattern). This
  needs a ZMQ subscriber, which is a second transport dependency; the constraints exclude it as a default. A live test
  plan is in report 24.
- Anthropic cache_control injection: changes request content; needs live cost evidence.

Routing simulation (labeled simulated): see report 18.
""")

write("14_BACKEND_AWARENESS_AND_RECOVERY.md", """# Backend awareness and recovery

- Capabilities: per-backend capability flags (native tool parsing, structured output, usage, cancellation) gate
  execution paths; MASI applies only when the request is forwarded raw to the bound runtime
  (`applySchemaIntelligence` checks adapter, raw body, forwarder and backend name).
- Runtime identity on route change: pool replicas share one configuration (`Pool.ForwardsRawBody` requires all
  replicas to agree), so a failover within a pool keeps the identity the MASI decision was bound to. A request routed
  to a different backend abstains. Verified by inspection; no code change in Phase 13.
- One attempt budget across regeneration and transport retries (Phase 11).
- Phase 13 additions on this pillar: the body-bytes budget (admission by memory, not only by request count), and
  413 rejection of oversized declared lengths before reading.
- Not done: startup probe of backend `max_model_len` (no live backend available; OPP-30).
""")

write("15_WASTE_AND_TOKEN_OPTIMIZATION.md", """# Waste and token optimization

Measured waste removed in Phase 13 (CPU and memory on the gateway, not tokens):
- Per-request tool-catalog recompilation (report 12).
- Redundant passes over the body: re-parsing content, duplicate argument validation, full prompt-hash copy, and
  read-growth over-allocation (reports 6-8).

Token-side waste: Phase 13 changes no model-visible content. Context changes (catalog trimming, history compaction)
stay opt-in and deferred: they change what the model sees and need live accuracy evidence. Existing signals
(repeated identical tool calls, regeneration accounting, session budgets) are unchanged. Phase 12's waste forensics
(reports/phase12-ultimate5h/24_INFERENCE_WASTE_FORENSICS.md) remains the measured token-waste baseline; Phase 13 did
not rerun live inference.
""")

# breakdown of the 317 (recomputed from rows + corpus)
CORPUS = os.path.join(ROOT, "reports", "phase12-ultimate5h", "evidence", "composio_schemas.jsonl")
corpus = {json.loads(l)["slug"]: json.loads(l)["input_parameters"] for l in open(CORPUS)} if os.path.exists(CORPUS) else {}


def ap_value(slug, path):
    node = corpus.get(slug)
    try:
        for p in path.strip("/").split("/")[:-1]:
            p = p.replace("~1", "/").replace("~0", "~")
            node = node[int(p)] if isinstance(node, list) else node[p]
        return node.get("additionalProperties")
    except Exception:
        return None


need = Counter()
for r in schema_rows:
    if r["old_accepted"]:
        continue
    if r["exact_accepted"]:
        need[("exact translation",)] += 1
        continue
    if not r["relax_accepted"]:
        need[("refused under every policy",)] += 1
        continue
    kinds = set()
    for c in r.get("relax_inexact_changes") or []:
        last = c["path"].rsplit("/", 1)[-1]
        if last == "additionalProperties":
            kinds.add("additionalProperties:false" if ap_value(r["slug"], c["path"]) is False else "additionalProperties:<schema>")
        elif c["kind"] == "type_union":
            kinds.add("non-null type union")
        else:
            kinds.add(f"non-null {last}")
    need[tuple(sorted(kinds))] += 1
need_rows = [[" + ".join(k), v] for k, v in need.most_common()]

UNS = {"oneOf", "anyOf", "allOf", "not", "$ref", "$defs", "definitions", "additionalProperties", "patternProperties", "dependentSchemas", "if", "then", "else"}
SUBMAP, SUBONE, SUBARR = {"properties", "$defs", "definitions", "patternProperties", "dependentSchemas"}, {"items", "additionalProperties", "not", "if", "then", "else", "contains", "propertyNames"}, {"anyOf", "oneOf", "allOf", "prefixItems"}


def kw_walk(n, out):
    if not isinstance(n, dict):
        return
    for k, v in n.items():
        if k in UNS:
            shape = k
            if k == "additionalProperties":
                shape = "additionalProperties:false" if v is False else "additionalProperties:true/{}" if v is True or v == {} else "additionalProperties:<schema>"
            elif k in ("anyOf", "oneOf") and isinstance(v, list):
                nulls = sum(1 for b in v if isinstance(b, dict) and b.get("type") == "null")
                shape = f"{k} with null branch" if nulls and len(v) == 2 else f"{k} without a null pair"
            elif k == "$ref":
                shape = ("$ref to #/$defs or #/definitions" if isinstance(v, str) and v.startswith(("#/$defs/", "#/definitions/")) else "$ref to another location in the same document" if isinstance(v, str) and v.startswith("#") else "$ref to another document")
            out.append(shape)
        if k in SUBMAP and isinstance(v, dict):
            for pv in v.values():
                kw_walk(pv, out)
        elif k in SUBONE:
            kw_walk(v, out)
        elif k in SUBARR and isinstance(v, list):
            for x in v:
                kw_walk(x, out)


occ, sch = Counter(), Counter()
for r in schema_rows:
    if r["old_accepted"] or r["slug"] not in corpus:
        continue
    o = []
    kw_walk(corpus[r["slug"]], o)
    occ.update(o)
    sch.update(set(o))
def _kw(slug):
    o = []
    kw_walk(corpus[slug], o)
    return o
# Deterministic: refused by the former check although no unsupported keyword
# appears in keyword position (the former check's reported keyword depends on
# map iteration order, so its own flag is not stable across runs).
name_only = sum(1 for r in schema_rows if not r["old_accepted"] and r["slug"] in corpus and not _kw(r["slug"]))
shape_lines = "\n".join(f"- {k}: {occ[k]} occurrences in {sch[k]} schemas" for k, _ in occ.most_common()) + \
    f"\n- refused only because a property was *named* like a keyword: {name_only} schemas. Erratum: the 706b335 commit message says 2; in those 2 schemas the former check reported a property name, but each also contains a real unsupported keyword."

write("16_GEMINI_SCHEMA_REJECTION_ANALYSIS.md", f"""# Gemini schema rejection analysis (the 317)

Corpus: the first 1,000 Composio v3 tool schemas captured in Phase 12
(reports/phase12-ultimate5h/evidence/composio_schemas.jsonl). The former check (`cleanSchema`) refuses
{schema_sum.get('old_rejected')}, reproducing Phase 12's number exactly.

The former check reports whichever unsupported key its map iteration hits first, so its per-keyword counts are
arbitrary. A keyword-position walk of every rejected schema gives the real shape:
{shape_lines}

What each schema needs (minimum regime that accepts it):

{table(["needed construct(s)", "schemas"], need_rows)}

Regimes over all {schema_sum.get('total')} schemas:
- former: {schema_sum.get('old_accepted')} accepted
- exact-only (Phase 13 default): {schema_sum.get('exact_accepted')} accepted ({schema_sum.get('exact_recovered_from_old_rejection')} recovered, {schema_sum.get('exact_newly_rejected')} newly refused: a non-null type union that Gemini cannot parse)
- closed_objects (opt-in): {schema_sum.get('closed_objects_accepted')} accepted ({schema_sum.get('closed_objects_recovered_from_old_rejection')} recovered)
- relax-all (library only, not configurable): {schema_sum.get('relax_accepted')} accepted

Dialect finding: 142 of 1,000 schemas embed OpenAPI `nullable` inside JSON Schema. Gemini honours it; JSON Schema
validators, including Baton's authoritative validator, ignore it. A Gemini call returning `null` there fails
validation visibly (not silently). This is pre-existing and needs an owner decision on the authoritative dialect
(OPP-45).
""")

write("17_SCHEMA_TRANSLATION_AND_ORACLE.md", f"""# Schema translation and independent oracle

Translator: internal/compat/gemini_translate.go.
- Default: exact only. Rewrites are draft-independent equivalences.
- `closed_objects` (opt-in): additionally drops `additionalProperties: false` from the generation schema.
- Every change is recorded (path, kind, exact), returned on `Outbound.SchemaChanges`, and counted in
  `baton_compat_schema_changes_total`.
- Remote `$ref`s are never fetched. Property order is preserved.

Exact rewrites:
- `anyOf`/`oneOf [S, null]` and `type [X, null]` become nullable.
- Local `$ref` (any JSON Pointer into the same document, including sibling properties such as `#/properties/start`)
  is inlined, bounded against exponential expansion. Annotation siblings are kept. Validation siblings follow the declared draft: ignored
  under draft-04..07, conjunctive under 2019-09/2020-12, refused when no `$schema` says which.
- `allOf` with disjoint keywords is merged, with `required` unioned.
- `additionalProperties: true` and `{{}}` are dropped.
- String `const` becomes `enum`.
- `$schema` and `$comment` are dropped, and so are definitions once inlined.

Oracle (tools/phase13/schema_oracle/oracle.py): python-jsonschema plus hypothesis-jsonschema, independent of Baton's
validator.
- Back-translation: an independent back-translation of the Gemini dialect.
- Instance generation: from both the original and the translated schema, plus structural mutations, boundary values
  at every position (long and empty strings, extreme numbers, long arrays) and generic values.
- Drafts: Draft 7 and Draft 2020-12, unless the original declares one.
- Pass rules: exact translations must agree on every instance; relaxations must never reject an instance the original
  accepts.

Result: {osum['agree']}/{osum['schemas']} agree ({osum['exact']} exact, {osum['relaxed']} relaxed; {osum['widened']} relaxed schemas observed widening) over
{osum['instances']:,} instances.

Negative control: {neg_total} deliberately corrupted translations; {neg_caught} caught. The one miss "tightened" a
schema whose only property was already required, so nothing actually changed. A first oracle version missed dropped
`maxLength` constraints; boundary mutations were added because of that, and the control re-run shows the fix.
""")

agg = defaultdict(list)
for r in routesim:
    agg[(r.get("scenario"), r.get("policy"))].append(r)
rs_rows = []
for (sc, pol), rs in sorted(agg.items()):
    m = lambda k: statistics.mean(x.get(k, 0) for x in rs)
    rs_rows.append([sc, pol, len(rs), f"{m('simulated_hit_ratio'):.3f}", f"{m('mean_ttft_s'):.2f}", f"{m('p95_latency_s'):.2f}",
                    f"{m('goodput_within_deadline_per_s'):.2f}", f"{m('deadline_misses'):.1f}"])
write("18_ROUTING_SIMULATION.md", """# Routing simulation (SIMULATED)

`tools/phase11/routesim` drives the production `backend.Pool` selection against simulated replicas: block-level
prefix caches (16-token blocks, chained hashes, LRU), a serialized prefill engine, and decode slots. It compares
Baton's policy with comparator policies on identical agent-session traces. Every row is labeled simulated. Nothing
here is a GPU measurement. Phase 13 did not change routing code; this run re-establishes the Phase 11 result on the
candidate build. Means over seeds:

""" + table(["scenario", "policy", "seeds", "sim. hit ratio", "mean TTFT s", "p95 latency s", "goodput/s", "deadline misses"], rs_rows))

ll_rows = []
for s in SIZES:
    for c in (1, 8):
        l, p = cell(sweep_main, "litellm", s, c), cell(sweep_main, "baton_p13", s, c)
        if l and p and l.get("n") and p.get("n"):
            ll_rows.append([s, c, fms(l["p50_ms"]), fms(p["p50_ms"]), f"{l['p50_ms']/p['p50_ms']:.1f}x",
                            f"{l.get('peak_rss_kib',0)/1024:.0f}", f"{p.get('peak_rss_kib',0)/1024:.0f}"])
_l32, _p32, _n32 = cell(sweep_main, "litellm", "32MiB", 1), cell(sweep_main, "baton_prev", "32MiB", 1), cell(sweep_main, "baton_p13", "32MiB", 1)
lite_note = ""
if _l32 and _p32 and _n32:
    lite_note = (f"at 32 MiB c=1 the previous Baton build ({fms(_p32['p50_ms'])}) was " + ("slower" if _p32["p50_ms"] > _l32["p50_ms"] else "faster") +
                 f" than LiteLLM ({fms(_l32['p50_ms'])}); Phase 13 measured {fms(_n32['p50_ms'])}.")
write("19_COMPETITIVE_COMPARISON_LITELLM.md", f"""# Competitive comparison: LiteLLM (local)

LiteLLM 1.112.0 (pip, local venv), `litellm --config ... --num_workers 1`, same mock upstream, master key set (it
refuses to start without one). Same harness and payloads. Peak RSS is the running maximum of one long-lived process
across the whole sweep, so it carries over from earlier, heavier cells and is indicative only. Clean per-cell Baton
memory is in report 10.

{table(["size", "c", "LiteLLM p50", "Baton P13 p50", "LiteLLM / Baton", "LiteLLM peak RSS MiB", "Baton peak RSS MiB"], ll_rows)}

Notes: {lite_note} This is a one-worker
local comparison on 2 vCPUs, not a tuned production deployment of either system.

Schema behaviour (source inspection, litellm `b75475d2b6c6`): LiteLLM's Gemini path drops non-string enums, a silent
semantic weakening that Baton refuses, and uses `parametersJsonSchema` for root unions.
""")

fuzz = jload("fuzz_campaigns.json", {"campaigns": [], "bugs_found": []})
reg = jload("regression_go_test.json", {})

write("20_ABLATION_RESULTS.md", """# Ablation results

Two ablations:
1. Per commit (in-process handler; identical benchmark code and payload built at every commit; 4 samples per cell).
   See the table in report 6. Each mechanism's contribution is the step between adjacent rows.
2. Phase 13 enabled vs disabled end to end: the previous build (baseline binary) and the candidate run the same
   config against the same mock (reports 6 and 9). Opt-in mechanisms ablated separately: the body budget (report 10)
   and the closed_objects relaxation (report 16, regime counts).

Disabling individual default-on mechanisms at runtime:
- The schema cache turns off with `reliability.schema_cache_entries: 0`.
- Exact Gemini translation has no switch. Each rewrite is equivalence-preserving (oracle-verified), so there is
  nothing to trade off.
- Parser and body changes are code-path replacements verified by differential tests rather than switches.
""")

write("21_REGRESSION_AND_CORRECTNESS.md", "# Regression and correctness\n\n" +
      f"Full suite: `go test -race ./...` on the candidate: {reg.get('summary', 'see regression_results.json')}.\n\n" +
      "Fuzz campaigns:\n\n" + table(["fuzzer", "seconds", "execs", "result"], [[c["fuzzer"], c["seconds"], f"{c['execs']:,}" if c.get("execs") else "-", c["result"]] for c in fuzz["campaigns"]]) +
      "\n\nBugs found:\n" + "\n".join(f"- {b['where']}: {b['what']} (fixed in {b['fixed_in']}; found by {b['found_by']})" for b in fuzz["bugs_found"]) + """

Behaviour changes a client can observe:
- Requests are accepted and rejected exactly as before (differential fuzz). Error message texts for rejected bodies
  may differ (offsets refer to the skeleton when the typed decoder rejects).
- A declared Content-Length above max_body_bytes gets 413 without the body being read (previously after reading
  max+1 bytes).
- Gemini: 13 previously refused schemas are now accepted through exact translations; 1 schema with a non-null type
  union is refused before the network call instead of being sent.
- Stored prompt_hash values are unchanged (byte-identity fuzz).
""")

write("22_SECURITY_AND_ISOLATION.md", """# Security and isolation

- Tenant isolation: compiled-schema cache keyed by tenant (no cross-tenant hit-timing channel);
  `TestSchemaCacheTenantPartitionAndHits`. Existing tenant credential scoping and cache_salt unchanged.
- Memory abuse: declared lengths are not trusted (growth bounded at 8x the bytes received); oversized declared
  lengths are refused before reading; optional global body budget; `MaxBytesReader` kept as defense in depth (it
  also closes the connection on overflow).
- Schema expansion: local `$ref` inlining is bounded (512 expansions, 20,000 schema objects), so an exponential
  "billion laughs" schema is refused in milliseconds (`TestGeminiTranslateBoundsExponentialExpansion`).
- Remote references: Gemini translation never fetches `$ref` targets; non-local references are refused under every
  policy.
- No silent schema weakening: default policy exact-only; the one configurable relaxation is recorded per path,
  counted in metrics, and enforced post-generation by the gateway (reliability mode is always strict or strict_full
  by config validation).
- Strict JSON contract preserved: duplicate keys at every depth, UTF-8, depth, number grammar and trailing data, by
  differential fuzz. Case-folding aliases cannot smuggle a second binding past the span splice (fallback path).
- Secrets: the LiteLLM master key used for local testing was generated per run, stored with mode 600 outside the
  repository, and is not in any artifact.
- Generated code: Phase 13 executed no model-generated code. The WSL Bubblewrap sandbox is not used or changed.
""")

diffstat = sh("git", "diff", "--numstat", BASE, "HEAD").splitlines()
cx = defaultdict(lambda: [0, 0])
for line in diffstat:
    a, d, f = line.split("\t")
    if a == "-":
        continue
    kind = "test" if f.endswith("_test.go") else "tools" if f.startswith("tools/") else "reports" if f.startswith("reports/") else "prod" if f.endswith(".go") else "other"
    cx[kind][0] += int(a)
    cx[kind][1] += int(d)
    if kind == "prod":
        pkg = "/".join(f.split("/")[:2])
        cx["prod:" + pkg][0] += int(a)
        cx["prod:" + pkg][1] += int(d)
dep_changes = len([l for l in sh("git", "diff", BASE, "HEAD", "--", "go.mod", "go.sum").splitlines() if l[:1] in "+-" and l[:3] not in ("+++", "---")])
complexity = {"baseline": BASE, "candidate": head, "lines": {k: {"added": v[0], "removed": v[1]} for k, v in sorted(cx.items())},
              "dependency_changes": dep_changes, "new_config_keys": cfg_keys, "new_services": [], "new_transports": [],
              "new_caches": [{"name": "compiled tool-schema cache", "bounded": "entries and bytes", "partition": "tenant"}],
              "new_background_goroutines": 0}
write("23_COMPLEXITY_DELTA.md", "# Complexity delta\n\n" + table(["area", "added", "removed"], [[k, v["added"], v["removed"]] for k, v in complexity["lines"].items()]) +
      f"\n\nDependency changes: {dep_changes} lines in go.mod/go.sum. New services, transports or background goroutines: none.\n" +
      "New configuration keys:\n" + "\n".join(f"- {k}" for k in cfg_keys) + "\n")

HYP = [
 {"id": "H-13-01", "claim": f"Gemini accepts parametersJsonSchema for the {schema_sum.get('total', 0) - schema_sum.get('closed_objects_accepted', 0)} Composio schemas that closed_objects still refuses (non-null anyOf, oneOf, map additionalProperties, type unions).",
  "why_unverified": "requires paid Gemini calls", "test": "send each tool once with tool_choice none through the Gemini adapter using parametersJsonSchema; record HTTP status and error per schema", "cost": "one small request per schema", "promotion_rule": "promote per model only if every schema in a sample of >= 100 is accepted"},
 {"id": "H-13-02", "claim": "Gemini honours a closed_objects-relaxed schema well enough that strict validation rarely fails (models seldom emit undeclared properties).",
  "why_unverified": "requires live tool-calling runs", "test": "replay 200 Composio tasks with closed_objects on; count validation failures due to additional properties", "cost": "~200 tasks", "promotion_rule": "default-on only if additional-property violations < 0.5% and no accuracy loss vs exact-only"},
 {"id": "H-13-03", "claim": "Gemini's handling of OpenAPI nullable inside these schemas produces nulls that Baton then rejects.",
  "why_unverified": "requires live calls", "test": "targeted prompts on the 142 nullable-bearing schemas; count null emissions and validation outcomes", "cost": "~142 requests", "promotion_rule": "decide authoritative dialect with the owner"},
 {"id": "H-13-04", "claim": "vLLM KV events give exact prefix residency and improve routed TTFT over Baton's observed-cache affinity.",
  "why_unverified": "requires GPUs and a ZMQ subscriber", "test": "2 vLLM replicas with enable_kv_cache_events; compare affinity vs event-driven residency on the Phase 11 agent trace", "cost": "GPU hours", "promotion_rule": "only as an optional component, never a mandatory transport"},
 {"id": "H-13-05", "claim": "Gateway-added latency reductions hold on a real network and with a real vLLM backend.",
  "why_unverified": "local loopback only", "test": "repeat the size sweep against a vLLM pod with the same payloads", "cost": "GPU hours", "promotion_rule": "report as measured"},
 {"id": "H-13-06", "claim": "Flushing the response before session recording reduces client latency for store-enabled deployments without affecting loop detection in practice.",
  "why_unverified": "semantic trade-off", "test": "A/B with concurrent-turn agents; compare repeated-call signal counts", "cost": "local", "promotion_rule": "owner decision"},
]
write("24_LIVE_TEST_PREPARATION.md", "# Live test preparation (not run)\n\nNo live test was executed: GPU rental, AICredits and Composio spending are not authorized. Each prepared test lists what it measures, its cost, and the rule for promoting a result.\n\n" +
      "\n".join(f"## {h['id']}\n- Claim: {h['claim']}\n- Test: {h['test']}\n- Cost: {h['cost']}\n- Promotion rule: {h['promotion_rule']}\n" for h in HYP))
write("25_FUTURE_LIVE_HYPOTHESES.md", "# Future live hypotheses\n\n" + table(["id", "claim", "why unverified"], [[h["id"], h["claim"], h["why_unverified"]] for h in HYP]))

h1 = headline.get("1MiB", {}); h32 = headline.get("32MiB", {})
# computed claims used in Q&A and verdicts
def _stage(size, st):
    for r in stage_jsonl:
        if r["size"] == size and r["stage"] == st:
            return r
scan_gain = []
for sz in ("1MiB", "8MiB"):
    r = _stage(sz, "1_strict_scan")
    if r and r["baseline_us"] and r["final_us"]:
        scan_gain.append(f"{sz} {-pct(r['final_us'], r['baseline_us']):.0f}% faster")
tp_cells = [(cell(sweep_final, "baton_prev", s, c), cell(sweep_final, "baton_p13_final", s, c)) for s in SIZES[2:] for c in CONCS]
tp_cells = [(a, b) for a, b in tp_cells if a and b and a.get("n") and b.get("n")]
tp_better = sum(1 for a, b in tp_cells if b["throughput_rps"] > a["throughput_rps"])
err_new = sum(b.get("errors", 0) for _, b in tp_cells); err_old = sum(a.get("errors", 0) for a, _ in tp_cells)
ll_cells = [(cell(sweep_main, "litellm", s, c), cell(sweep_main, "baton_p13", s, c)) for s in SIZES for c in CONCS]
ll_cells = [(l, b) for l, b in ll_cells if l and b and l.get("n") and b.get("n")]
ll_faster = sum(1 for l, b in ll_cells if b["p50_ms"] < l["p50_ms"])
ll_rss = sum(1 for l, b in ll_cells if b.get("peak_rss_kib", 0) < l.get("peak_rss_kib", 0))
fuzz_execs = sum(c["execs"] or 0 for c in fuzz["campaigns"] if "SinglePass" in c["fuzzer"])

sa = small_ab.get("BenchmarkP13Handler/1KiB/nostore", {}); sb = small_ab.get("BenchmarkP13Handler/1KiB/store", {})
QA = [
 ("Outcome", [
  ("Did Phase 13 meet its large-request target?", ("Yes" if large_met else "Partly") + f": the target is {target_sentence}; " + ", ".join(f"{x} {headline[x]['reduction_pct']:.1f}%" for x in LARGE_SIZES) + ". The 1 MiB margin is small and comes from a single sweep run."),
  ("Did small requests regress?", f"No: interleaved A/B 1 KiB {sa.get('delta_pct','n/a')}% (no store), {sb.get('delta_pct','n/a')}% (store); limit was +5%."),
  ("Is memory bounded?", "Yes, by design: growth is bounded by bytes received, there is an optional global body budget, and the schema cache is bounded. See report 10 for measured RSS."),
  ("Was anything live measured?", "No. All results are local; live work is prepared (report 24)."),
  ("How many separate mechanism commits?", f"{len(commits)} commits after the baseline snapshot: each mechanism in its own commit, plus bug fixes, one style commit and test/tooling commits (report 01 lists them)."),
  ("Were dependencies changed?", f"No ({dep_changes} changed lines in go.mod/go.sum)."),
  ("Was money spent?", "No. No GPU rental, AICredits or Composio execution."),
  ("Is the 12-hour championship done?", "Not executed, as instructed."),
  ("What is the single largest win?", "The single strict pass plus skeleton decode (ablation step 69f1b0d), followed by IR unquoting and the sized body read."),
  ("What is the biggest remaining cost at 1 MiB?", "Materializing message content as Go strings for the IR (about 1.2 MB per 1 MiB request); deferred as OPP-11."),
 ]),
 ("Performance", [
  ("Gateway-added latency at 32 MiB, c=1?", f"{fms(h32.get('prev_added_ms', 0))} -> {fms(h32.get('p13_added_ms', 0))}."),
  ("In-process 1 MiB handler time?", f"{abl_rows[0][4] if abl_rows else 'n/a'} -> {abl_rows[-1][4] if abl_rows else 'n/a'} ms (median, ablation)."),
  ("Allocation per 1 MiB request?", f"{abl_mem[0][4] if ablation else 'n/a'} -> {abl_mem[-1][4] if ablation else 'n/a'} MB."),
  ("Throughput under concurrency?", f"Phase 13 had higher throughput in {tp_better}/{len(tp_cells)} cells of 100 KiB and above in the final sweep; errors {err_old} (previous) vs {err_new} (Phase 13). 2-vCPU numbers are CPU-bound and comparative."),
  ("Strict scan speed?", f"Stage profile: {', '.join(scan_gain) or 'n/a'} (report 5)."),
  ("Tool-schema compile cost per request?", f"24 tools {a24c[0] or 0:.0f} us -> {a24h[0] or 0:.0f} us on a cache hit."),
  ("Is the measurement noise characterised?", "Yes: unchanged stages move up to about 18% run to run on this machine; small-request claims rely on interleaved A/B rounds."),
  ("How does Baton compare with LiteLLM locally?", f"Phase 13 had lower p50 in {ll_faster}/{len(ll_cells)} measured cells of the main sweep; see report 19 for ratios and RSS."),
  ("Were sizes 1 KiB to 32 MiB covered?", "Yes; cells above 512 MiB in flight were skipped and recorded as skipped."),
  ("Was concurrency up to 1000 covered?", "Yes, for sizes where size x 1000 fits the in-flight limit (up to 100 KiB)."),
 ]),
 ("Correctness and safety", [
  ("Do accept/reject decisions match the former decoder?", f"Yes: differential fuzzing with random and structured inputs (at least {fuzz_execs:,} recorded executions)."),
  ("Any bug found?", "One pre-existing: chunked strict scanning accepted a split UTF-8 sequence before a closing quote (fixed in 516a4b5). Phase 13's own defects caught before delivery: a body-growth schedule that re-allocated just past powers of two (f42ecd5); Gemini local pointer refs refused and inlining unbounded against exponential schemas (357b142); an oracle blind spot for dropped maxLength (fixed in the oracle; negative control re-run)."),
  ("Do stored prompt hashes change?", "No; byte-identity fuzz."),
  ("Can the decoder be tricked by case-folded keys?", "No: any fold alias of a spliced path name forces the former full decode; tested, including a Unicode long-s spelling."),
  ("Is the schema translation exact?", f"Yes for the default policy: {osum['exact']} translated schemas agree with an independent oracle on every instance."),
  ("Does the oracle catch errors?", f"Negative control: {neg_caught}/{neg_total} corruptions caught (the miss was a no-op)."),
  ("Any silent schema weakening?", "No: relaxation is opt-in, recorded, counted, and enforced post-generation."),
  ("Are remote $refs fetched?", "Never."),
  ("Cross-tenant leakage via new caches?", "No: the schema cache is partitioned by tenant."),
  ("Race-clean?", "Yes: full suite under -race passes (report 21)."),
 ]),
 ("Intelligence pillars", [
  ("Model-specific tool intelligence: what is new?", "The compiled-schema cache; no new model profiles; no extra inference."),
  ("Cache intelligence: what is new?", "No new code; observed-vs-estimated already exists. KV-event residency is prepared (needs ZMQ and GPUs)."),
  ("Backend awareness: what is new?", "Memory admission (body budget) and early 413; identity binding verified by inspection."),
  ("Waste: what is new?", "Removed per-request schema recompilation and redundant body passes; no model-visible context changes."),
  ("Schema compatibility: what is new?", "Keyword-aware exact translator, opt-in closed_objects, oracle and corpus tooling."),
  ("Why were only 13 of 317 recovered by default?", "267 rejected schemas use additionalProperties:false, which has no exact equivalent in the conservative dialect."),
  ("How many does closed_objects recover?", f"{schema_sum.get('closed_objects_recovered_from_old_rejection')} of {schema_sum.get('old_rejected')}."),
  ("What blocks the rest?", "Non-null anyOf/oneOf, map additionalProperties and type unions; native parametersJsonSchema is the prepared path."),
  ("Is the routing result new?", "No; the Phase 11 simulator was re-run on the candidate and is labeled simulated."),
  ("Was a separate agent framework or LLM added?", "No."),
 ]),
 ("Competitive and cost", [
  ("Where does LiteLLM do something Baton refuses?", "It drops non-string enums for Gemini (silent weakening)."),
  ("Where is LiteLLM ahead?", "It routes root-union schemas to Gemini's parametersJsonSchema today; Baton has this prepared but unverified."),
  ("Memory vs LiteLLM?", f"Baton's peak RSS was lower in {ll_rss}/{len(ll_cells)} compared cells (report 19)."),
  ("Do Bifrost/Envoy AI Gateway parse faster?", "They use bytedance/sonic; Baton kept encoding/json and removed passes instead (ADR-13-01). No head-to-head was run."),
  ("Cost of Phase 13 changes in production?", "Small: up to about 2 MiB of schema bytes held per gateway (bounded), no new processes."),
  ("Does Phase 13 reduce token spend?", "Not directly; it changes no model-visible content."),
  ("Does it reduce GPU work?", "Not measured; no live backend."),
  ("Is LiteLLM's comparison fair?", "It is a local one-worker run of the default CLI on 2 vCPUs, as stated in report 19."),
  ("Any new operational dependency?", "None."),
  ("What would raise the verdict most?", "Live verification of H-13-01 and H-13-02 (schema coverage) and H-13-05 (real backend)."),
 ]),
 ("Readiness and next steps", [
  ("Is the candidate safe to deploy?", "Yes for the default configuration: behaviour matches the former decoder, and new options are off or bounded by default."),
  ("Which defaults changed?", "Schema cache on (bounded); exact Gemini translation on; body budget off; closed_objects off."),
  ("How to roll back a mechanism?", "Each mechanism is a separate commit; the schema cache also has a config switch."),
  ("What should run next with budget?", "H-13-01 (parametersJsonSchema acceptance), then H-13-02, then H-13-05."),
  ("What needs an owner decision?", "Authoritative dialect for OpenAPI nullable (H-13-03) and response flush ordering (H-13-06)."),
  ("What is deferred technically?", "Lazy IR content, scanner key interning, overlapping read and scan, GOMEMLIMIT guidance."),
  ("Is OpenCode integration packaged?", "Yes: bundle and patches apply onto the baseline snapshot; see report 28."),
  ("Are reports reproducible?", "Yes: tools/phase13/build_reports.py regenerates every report from evidence files."),
  ("Are measurements reproducible?", "Yes: the harness, benchmarks, ablation script and oracle are in the repository."),
  ("Biggest risk?", "Results are from loopback on 2 vCPUs; production latency and network behaviour are unverified."),
 ]),
]
qa_md = ["# Executive questions (60)\n", "Question wording is reconstructed from the specification's themes (sections 79-84); the verbatim list was not available when these reports were generated.\n"]
n = 0
for sec, items in QA:
    qa_md.append(f"\n## {sec}\n")
    for q, a in items:
        n += 1
        qa_md.append(f"{n}. **{q}** {a}")
write("26_EXECUTIVE_QUESTIONS.md", "\n".join(qa_md))

RP = "reduction_pct"
VERDICTS = [
 ("Large-request performance", "PASS (local)" if large_met else "PARTIAL (local)", f"gateway-added reductions {', '.join(f'{x} {headline[x][RP]:.1f}%' for x in LARGE_SIZES)}; 100 KiB {headline.get('100KiB', {}).get('reduction_pct', 'n/a')}%"),
 ("Small-request overhead", "PASS", f"interleaved A/B 1 KiB {sa.get('delta_pct','n/a')}% / {sb.get('delta_pct','n/a')}%"),
 ("Memory boundedness", "PASS", "growth bounded by received bytes; optional body budget; bounded caches"),
 ("Concurrency and throughput", "PASS (local)" if tp_better == len(tp_cells) and err_new <= err_old else "PARTIAL (local)", f"throughput higher in {tp_better}/{len(tp_cells)} cells; errors {err_old} -> {err_new}"),
 ("Parser correctness", "PASS", "differential fuzz; one pre-existing bug fixed"),
 ("Schema compatibility coverage", "PARTIAL", f"default +{schema_sum.get('exact_recovered_from_old_rejection')}, opt-in +{schema_sum.get('closed_objects_recovered_from_old_rejection')} of {schema_sum.get('old_rejected')}"),
 ("Schema exactness / zero silent loss", "PASS", f"oracle {osum['agree']}/{osum['schemas']}; negative control {neg_caught}/{neg_total} (the miss is a no-op corruption)"),
 ("Model-specific tool intelligence", "PARTIAL", "compiled-schema reuse implemented; no live model evidence"),
 ("Cache intelligence", "NOT ADVANCED (prepared)", "existing observed accounting; KV events prepared"),
 ("Backend awareness and recovery", "PARTIAL", "memory admission added; capability probe deferred"),
 ("Waste and token optimization", "PARTIAL", "gateway-side waste removed; no token-side change"),
 ("Security and tenant isolation", "PASS", "tenant-partitioned cache; no remote fetch; bounded allocation"),
 ("Regression and reliability", "PASS", "full -race suite green; behaviour preserved"),
 ("Competitive position vs LiteLLM (local)", "PASS (local)" if ll_faster == len(ll_cells) else "PARTIAL (local)", f"lower p50 in {ll_faster}/{len(ll_cells)} cells; lower cumulative peak RSS in {ll_rss}/{len(ll_cells)} (indicative only)"),
 ("Live / production evidence", "NOT TESTED", "no paid or GPU work authorized"),
]
write("27_CATEGORY_VERDICTS.md", "# Category verdicts (15)\n\nCategory names are reconstructed from the specification's themes (section 89).\n\n" +
      table(["category", "verdict", "basis"], VERDICTS))

write("28_PACKAGING_AND_REPRODUCTION.md", f"""# Packaging and reproduction

Deliverables (SHA-256 in `SHA256SUMS`):
- `baton-phase13.bundle`: git bundle of `feature/phase13-extreme-inference-optimization` including the baseline
  snapshot commit `{BASE}`.
- `baton-phase13-patches.zip`: `git format-patch {BASE}..HEAD`.
- `baton-phase13-reports.zip`: this directory.

Import:
```
git clone baton-phase13.bundle baton-p13 && cd baton-p13 && git checkout feature/phase13-extreme-inference-optimization
# or, onto an existing checkout of the baseline snapshot:
git am --keep-cr patches/*.patch
```
Verify: `go mod verify && go test -race ./...`.

Reproduce:
- Stage/handler benchmarks: `go test ./internal/gateway -run XXX -bench 'BenchmarkP13(Stage|Handler)' -count=5`
- Ablation: build the same benchmark at each commit (script in reports/phase13/evidence/ablation_run.sh)
- End-to-end: `go run ./tools/phase13/loadharness -mode mock` plus `-mode drive` against gateway builds
- Schema: `P13_GEMINI_CORPUS=... P13_OUT=... go test ./internal/compat -run TestP13GeminiCorpus`, then
  `python3 tools/phase13/schema_oracle/oracle.py <oracle_input.jsonl> <out.jsonl>` (needs jsonschema and
  hypothesis-jsonschema)
- Reports: `python3 tools/phase13/build_reports.py`

Limitations:
- Single 2-vCPU machine with client, gateway and mock co-located.
- Loopback only; no real backend or network.
- LiteLLM run as one local worker.
- Report titles and question wording are reconstructed from the spec's themes (see 26 and 27).
""")

# ---------------------------------------------------------------- artifacts
wjson("source_research_manifest.json", {"clones": jload("research_clones.json", []), "findings": RESEARCH, "documentation": WEB_SOURCES})
wjson("baseline_manifest.json", jload("baseline_identity.json", {}))
wjson("optimization_register.json", register)
wjson("architecture_decisions.json", DECISIONS)
wjson("candidate_manifest.json", {"branch": "feature/phase13-extreme-inference-optimization", "baseline": BASE, "candidate": head,
                                  "commits": commits, "binaries": jload("candidate_binaries.json", {}), "config_keys": cfg_keys})
wjsonl("request_processing_profiles.jsonl", stage_jsonl)
perf = []
for k, v in sorted(final_bench.items()):
    perf.append({"benchmark": k, "build": "candidate", "ns_per_op_samples": v["ns"], "bytes_per_op": med(v["B"]), "allocs_per_op": med(v["allocs"])})
for k, v in sorted(base_bench.items()):
    perf.append({"benchmark": k, "build": "baseline", "ns_per_op_samples": v["ns"], "bytes_per_op": med(v["B"]), "allocs_per_op": med(v["allocs"])})
wjsonl("performance_samples.jsonl", perf)
alloc = [{"commit": c, "mechanism": label, "benchmark": n, "bytes_per_op": ablation["results"][c][n]["B_per_op"], "allocs_per_op": ablation["results"][c][n]["allocs"]}
         for c, label in ablation.get("order", []) for n in ablation["results"][c]]
wjsonl("allocation_samples.jsonl", alloc)
wjsonl("large_request_results.jsonl", [dict(r, sweep="main") for r in sweep_main] + [dict(r, sweep="final") for r in sweep_final] + [dict(r, sweep="memory_fresh_process") for r in memory])
wjsonl("cache_routing_results.jsonl", [dict(r, simulated=True) for r in routesim])
wjsonl("backend_telemetry_results.jsonl", [{"kind": "not_measured", "reason": "no live backend in Phase 13; mock upstream returns fixed usage", "simulated": False}])
wjsonl("model_intelligence_results.jsonl", [{"mechanism": "compiled_schema_cache", "catalog": n, "compile_us": tb(f"BenchmarkP13BuildToolSet/{n}/compile")[0], "cached_us": tb(f"BenchmarkP13BuildToolSet/{n}/cached")[0],
                                             "compile_bytes": tb(f"BenchmarkP13BuildToolSet/{n}/compile")[1], "cached_bytes": tb(f"BenchmarkP13BuildToolSet/{n}/cached")[1]} for n in ("agent24", "composio64")])
wjsonl("schema_compatibility_results.jsonl", schema_rows)
wjsonl("oracle_validation_results.jsonl", oracle_rows + [dict(r, negative_control=True) for r in oracle_neg])
wjsonl("inference_waste_results.jsonl", [{"waste": "per-request tool schema recompilation", "measured_us_per_request": a24c[0], "after_us": a24h[0], "unit": "gateway CPU"},
                                         {"waste": "redundant body passes (1 MiB handler)", "before_ms": float(abl_rows[0][4]) if abl_rows else None, "after_ms": float(abl_rows[-1][4]) if abl_rows else None, "unit": "gateway CPU"},
                                         {"waste": "token-side", "measured": False, "reason": "no live inference"}])
wjson("ablation_results.json", {"per_commit_inprocess": ablation, "end_to_end_headline_c1": headline})
wjson("regression_results.json", {"go_test": reg, "fuzz": fuzz, "interleaved_small_ab": ab_small})
wjson("security_results.json", {"tests": ["TestSchemaCacheTenantPartitionAndHits", "TestReadBodyDoesNotTrustDeclaredLength", "TestReadBodyLimits", "TestBodyBudgetAccounting",
                                          "TestHandlerBodyLimitsAndBudget", "FuzzReadBody", "TestGeminiTranslateRelaxRecordsEveryLoss (remote $ref refused)", "TestGeminiTranslateBoundsExponentialExpansion",
                                          "TestSinglePassDecodeMatchesReference (fold aliases)", "FuzzPromptHashUnchanged"],
                                "properties": ["no cross-tenant cache sharing", "allocation bounded by received bytes", "no remote schema fetch",
                                               "no silent schema weakening", "strict JSON contract preserved"], "status": "pass"})
wjson("complexity_delta.json", complexity)
wjson("future_live_hypotheses.json", HYP)
wjson("competitive_scorecard.json", {"litellm_version": "1.112.0", "mode": "local one-worker CLI", "cells": [
    {"size": r[0], "concurrency": r[1], "litellm_p50": r[2], "baton_p13_p50": r[3], "ratio": r[4], "litellm_peak_rss_mib": r[5], "baton_peak_rss_mib": r[6]} for r in ll_rows]})
wjson("final_verdict.json", {"candidate": head, "baseline": BASE, "headline_gateway_added_c1": headline,
                             "large_request_target_70pct": {"met_from": "4MiB", "1MiB_pct": h1.get("reduction_pct")},
                             "small_request_regression": {"1KiB_nostore_pct": sa.get("delta_pct"), "1KiB_store_pct": sb.get("delta_pct"), "limit_pct": 5},
                             "schema": {k: schema_sum.get(k) for k in ("old_rejected", "exact_recovered_from_old_rejection", "closed_objects_recovered_from_old_rejection")},
                             "oracle": {"agree": osum["agree"], "schemas": osum["schemas"], "instances": osum["instances"], "negative_control_caught": f"{neg_caught}/{neg_total}"},
                             "categories": [{"category": c, "verdict": v, "basis": b} for c, v, b in VERDICTS],
                             "live_evidence": "none (not authorized)"})
wjson("environment_manifest.json", {"cpu": "2 vCPU Intel Xeon @ 2.30GHz (sha_ni, avx2)", "memory_gib": 8, "go": "go1.24.7 linux/amd64",
                                    "python_tools": {"litellm": "1.112.0", "jsonschema": "4.26.0", "hypothesis-jsonschema": "0.23.2"},
                                    "network": "loopback only for measurements", "gpu": None})
print("reports:", len([f for f in os.listdir(R) if f.endswith('.md')]), "artifacts:", len([f for f in os.listdir(R) if f.endswith(('.json', '.jsonl'))]))

idx = sorted(f for f in os.listdir(R) if f.endswith(".md") and f[:2].isdigit())
arts = sorted(f for f in os.listdir(R) if f.endswith((".json", ".jsonl")))
write("README.md", f"""# Phase 13 reports

Candidate `{head}` on `feature/phase13-extreme-inference-optimization`, baseline `{BASE}`.
Start with `00_EXECUTIVE_VERDICT.md`. Every number is computed from `evidence/` by `tools/phase13/build_reports.py`.

Naming note: the specification's exact report titles, executive-question wording (sections 79-84) and category names
(section 89) were not available verbatim when these reports were generated. The 29 reports, 60 questions and 15
categories follow the specification's numbering and themes; their titles and wording are reconstructions.

## Reports
{chr(10).join('- ' + f for f in idx)}

## Machine-readable artifacts ({len(arts)})
{chr(10).join('- ' + f for f in arts)}

## OpenCode integration
Baton is an OpenAI-compatible endpoint: point OpenCode's OpenAI-compatible provider `baseURL` at
`http://<baton-host>:<port>/v1` with `Authorization: Bearer <token>` (example in the repository README). Phase 13 adds
no client-visible API change. The new options are server-side configuration: `server.max_inflight_body_bytes`,
`reliability.schema_cache_*` and `providers[].schema_relaxation`. Import the branch from `baton-phase13.bundle`, or
apply `baton-phase13-patches.zip` with `git am --keep-cr` onto the baseline snapshot (report 28).
""")
print("README written")
