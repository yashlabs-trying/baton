#!/usr/bin/env python3
"""Build the Phase 13.7 structured evidence files (registers, manifests,
verdict) from measured results already in reports/phase13.7/evidence.
Numbers are read from evidence files; register text is the analysis.
usage: build_evidence.py <repo root>
"""
import hashlib
import json
import os
import subprocess
import sys

ROOT = sys.argv[1]
E = os.path.join(ROOT, "reports", "phase13.7", "evidence")


def jl(name):
    return [json.loads(l) for l in open(os.path.join(E, name)) if l.strip()]


def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for b in iter(lambda: f.read(1 << 20), b""):
            h.update(b)
    return h.hexdigest()


def git(*a):
    return subprocess.check_output(["git", "-C", ROOT] + list(a), text=True).strip()


def dump(name, obj):
    with open(os.path.join(E, name), "w") as f:
        json.dump(obj, f, indent=1, sort_keys=True)
        f.write("\n")


fs = json.load(open(os.path.join(E, "forensics_summary.json")))
waste = json.load(open(os.path.join(E, "inference_waste_summary.json")))
appl = jl("model_applicability_results.jsonl")
cf = {r["partition"]: r for r in appl if r.get("experiment") == "masi_recovery_counterfactual"}
scan = [r for r in appl if r.get("experiment") == "escape_signature_detector_all_recorded"][0]
tf = jl("transport_fault_results.jsonl")
real = {r["file"]: r for r in tf if r.get("source") == "real_stack"}

# ---------------------------------------------------------------- manifests
snap = "/mnt/user-data/uploads/baton-qual8-real-agent-validation-2026-12-03.zip"
dump("baseline_manifest.json", {
    "phase13_6_snapshot_zip": os.path.basename(snap), "phase13_6_snapshot_sha256": "fc81ca5d0b941cbb75fe7084e5134a02057888f805fe34fe9c6001feb19b4927",
    "phase13_6_reported_head": "879fd9d", "phase13_6_reported_tag": "phase13.6-measured-candidate",
    "phase13_6_bundle_sha256_reported": "4814092ea60bc78706aab105a73d9f82b84ec61ea050bca4411ae99048fea73e",
    "phase13_6_reports_zip_sha256_reported": "ec6071779d419bc35e78b1e80346c9bae5ad9361d1d9bc6ac5a481e9ffb50d9b",
    "bundle_and_reports_zip_supplied": False,
    "verification": "The snapshot has no .git, bundle or reports zip, so the two reported SHA-256 values could not be checked. "
                    "Production source in the snapshot equals Phase 13.5 87a660d (tree b467c875...) plus the propertyNames fix "
                    "(877907f in the original history), byte for byte; reproduced as import commit d2d42d4.",
    "import_commit": "d2d42d4", "import_tree": git("rev-parse", "d2d42d4^{tree}"),
    "phase13_5_head": "87a660d", "phase13_5_tree": "b467c8756ecd4116acd4c310bd7c685d5147a6d0",
    "measured_13_6_binary_sha256": "8cd68fd748d7b94615eb92a8beb96f944e212e10da4a8d3a43de62751f6f78b9",
    "measured_13_6_binary_go_version": "go1.27.0 (module version v0.0.0-20261203044228-877907f18091+dirty)",
    "local_toolchain": "go1.24.7; net/http shouldRetryRequest and mapRoundTripError identical to go1.27.0 (diffed)",
    "missing_13_6_artifacts": fs["missing_artifacts"],
})

# ------------------------------------------------------------- hypotheses
H = []


def hyp(i, title, evidence, models, mech, regress, tokens, cache, overhead, exp, controls, promote, status):
    H.append({"id": "H%02d" % i, "title": title, "supporting_evidence": evidence, "applicable_models": models,
              "expected_mechanism": mech, "possible_regressions": regress, "token_impact": tokens, "cache_impact": cache,
              "gateway_overhead": overhead, "minimal_decisive_experiment": exp, "required_controls": controls,
              "promotion_criterion": promote, "status": status})


hyp(1, "Failure-conditioned MASI (recover) keeps the historical gain and removes the fresh-task perturbation",
    "Detector: 290/290 flagged trajectories failed, 0 successes flagged (811 recorded trajectories). Offline replay: historical 2->16/16 (always-on 15/16), "
    "P12 fresh 7->9/16 (always-on 8/16), 13.6 fresh unchanged vs Direct (always-on 10->7).",
    "Qwen2.5-7B-Instruct-AWQ + vLLM 0.10.2 + Hermes (profile-pinned)",
    "Send the original request; regenerate once with the profile representation only when the double-escape signature appears.",
    "Extra call on escape-literal tasks that MASI cannot fix (P12 escape: 10 wasted calls, 0 gains); one call of latency on recovered turns.",
    "+1 call per flagged turn only; 0 otherwise", "Original prefix unchanged; recovery request misses the cache for the tools block",
    "JSON decode of flagged-candidate arguments only; no cost without tool calls", "Sealed holdout arms A/D/E/F, 2 repetitions",
    "A Direct, D transparent, F direct-transformed, C 13.6 always-on", "E >= D on every family and E > D on code_create_multiline (one-sided exact p<0.05); "
    "E non-inferior to A overall at 5 points", "IMPLEMENTED (experimental, schema_intelligence.mode: recover)")
hyp(2, "Always-on MASI is a prompt perturbation outside its evidenced failure",
    "13.6 fresh: 4 direct-only vs 1 MASI-only, all in run-then-stop ordering, none involving escaping; McNemar p=0.375",
    "same profile", "Root additionalProperties removal changes every tool block, so greedy trajectories diverge on unrelated tasks",
    "n/a (explanatory)", "-40 to -160 prompt tokens per call", "Changes the tools prefix", "none", "Arms C vs D on holdout",
    "D transparent", "C < D on non-code families would confirm", "STRONG EVIDENCE (offline); live test preregistered")
hyp(3, "Transparent Baton is byte-identical to Direct when transport succeeds",
    "13.6 fresh: Baton-off identical to Direct (tool calls, results, token counts) on 23/23 tasks without EOF; P12 A==D on 16/16",
    "any", "Raw-body forwarding of unchanged requests", "none expected", "0", "identical prefix", "measured 0.4-2 ms local",
    "Holdout D vs A trajectory identity", "A", ">=95% identical trajectories and 0 transport errors", "CONFIRMED on recorded data")
hyp(4, "Final-artifact omission after a passing scratch test is the dominant model failure",
    "9-10 trajectories per arm (fresh): the model fixes code in run_python, sees success, ends without writing solution.py",
    "Qwen2.5-7B (others untested)", "Model treats sandbox success as task completion", "n/a", "failed trajectories hold 53-72% of tokens",
    "n/a", "n/a", "Holdout with the run_python import fix (harness)", "all arms", "Measure share of cf/cc failures in this family",
    "STRONG EVIDENCE; not gateway-controllable without task semantics")
hyp(5, "The run_python -I harness defect depressed every arm's success",
    "11 import failures in Direct trajectories; models then re-defined functions in the sandbox and often never wrote the file",
    "all", "Agent tests cannot import the workspace module", "none", "fewer wasted turns", "n/a", "n/a",
    "Holdout runner (fixed) vs 13.6 runner on a subset", "same arm", "Absolute success rises for all arms; arm differences unchanged",
    "CONFIRMED defect; effect size UNRESOLVED (no GPU)")
hyp(6, "Client-authorized tool subsets cut prompt tokens without losing required tools",
    "Fresh: tool schemas ~39% of prompt tokens re-sent per call; unused tools ~18%; observed-use pruning recall 11/11",
    "all", "Fewer schema tokens, smaller tool-choice space", "Removing a tool the model needs; prefix churn when the set changes",
    "-18% prompt tokens (upper bound, this workload)", "Stable per conversation if decided once", "small",
    "Holdout with client-declared tool subsets per task family", "full catalog", "No success loss; tokens -10%",
    "NOT IMPLEMENTED (needs a client contract; Baton must not prune silently)")
hyp(7, "Observation masking (keep latest k tool results) reduces tokens at no success cost",
    "Lindenbauer et al. 2025 (SWE-agent); 13.6 fresh: k=1 would remove only ~3% of prompt tokens (short tasks)",
    "all", "Drop stale observations", "Loss of information the model needs later", "-3% here; larger on long agents", "breaks prefix after the masked turn",
    "small", "Long-horizon holdout subset", "unmasked", "No success loss", "NOT IMPLEMENTED (low value on this workload; needs client authorization)")
hyp(8, "Constrained decoding (structural tags) removes malformed tool calls",
    "vLLM tool_choice=required uses guided decoding; NVIDIA Dynamo structural tags; 13.6 failures were not malformed calls",
    "runtime-dependent", "Grammar-constrained arguments", "Grammar may lower quality; engine version coupling", "0", "none", "none (engine-side)",
    "Holdout with tool_choice=required on tool tasks", "auto", "Fewer invalid calls without success loss", "NOT TESTED (no observed failure it would fix)")
hyp(9, "Identical greedy regeneration rarely changes the outcome on an unattested runtime",
    "13.6/P12 replays identical at concurrency 1; vLLM/SGLang document batch-dependent numerics",
    "all", "Batch-size-dependent kernels", "Suppression may forfeit a flip to success", "saves <=1 call per failing request",
    "n/a", "fingerprint hash per regeneration", "Concurrency-8 repeated-request experiment on GPU", "concurrency 1",
    "Measured flip rate p; keep suppression only if p x success value < call cost", "IMPLEMENTED correction (attestation required)")
hyp(10, "Keep-alive close race explains every 13.6 EOF",
     "Real ssh+uvicorn reproduction: identical error strings for Baton and Direct; 13.6 EOFs returned in <=227 ms; Direct had 2 of the same",
     "any upstream with a short keep-alive behind added latency", "Request crosses server idle close", "n/a", "n/a", "n/a", "n/a",
     "Live tunnel log + transport_trace", "Direct", "Every live EOF classified stale with idle_ms near the server timeout",
     "STRONG EVIDENCE (mechanism CONFIRMED in reproduction; field logs absent)")
hyp(11, "Stale-connection replay removes client-visible EOFs without duplicate execution",
     "Fixture A: 1000/1000 -> 0/1000 failures, 1 upstream execution each; real stack 2000 requests: 335 -> 0",
     "any", "Replay only reused-connection, pre-first-byte closes within 1 s of the write", "Duplicate execution if a server closes after accepting",
     "0", "0", "3 httptrace hooks: +6 allocs/request, time within noise", "Live D arm", "13.6 C arm", "0 transport errors in D", "IMPLEMENTED")
hyp(12, "Idle timeout below the server keep-alive prevents the race",
     "Real stack: idle_conn_timeout 800 ms vs server 1 s -> 0 errors and 0 replays in 150 requests",
     "uvicorn/vLLM/SGLang", "Client discards before the server closes", "Extra dials for idle gaps between the two timeouts", "0", "0", "dial cost",
     "Live D arm with 4 s", "90 s", "0 stale events", "IMPLEMENTED (config; 4 s in configs/baton.yaml)")
hyp(13, "Size-aware admission removes head-of-line blocking without unbounding memory",
     "Mixed workload, 3 runs: 1 MiB successes 205 -> 349 mean, p50 ~1.15 s -> ~0.68 s; peak RSS unchanged within noise",
     "n/a", "Bounded bypass with aging", "Large-request starvation (bounded by max_bypass and max_wait/2)", "0", "0", "O(waiters) at grant time",
     "Repeat with 4 tenants", "strict FIFO", "No large-class loss beyond noise", "IMPLEMENTED")
hyp(14, "Runtime-correct assistant tool-call history encoding improves later tool selection",
     "No 13.6 evidence of history-encoding divergence (Baton-off identical to Direct)", "Hermes templates", "Template fidelity", "n/a", "0", "0", "0",
     "Captured prompts (new runner) diffed per arm", "Direct", "Any arm whose rendered history differs", "REFUTED for 13.6 (identical trajectories)")
hyp(15, "Stable tool serialization preserves reusable prefixes",
     "All 13.6 arms hit 1,184 cached tokens on repeat; Baton forwards raw bytes", "vLLM prefix cache", "Byte-stable tools block", "n/a", "0",
     "keeps reuse", "0", "Warm-latency protocol", "Direct", "Equal cached tokens across arms", "CONFIRMED (13.6 metrics)")
hyp(16, "The 13.6 warm-latency gap (Baton 920 vs Direct 537 ms) is gateway overhead",
     "Same data: an earlier 2,730-token cell had Baton 274 vs Direct 643 ms; each cell n=1 over a WAN tunnel; local gateway cost 0.4-2 ms",
     "n/a", "n/a", "n/a", "0", "0", "n/a", "30 interleaved streaming pairs (warm_latency.py)", "Direct", "Median warm TTFT within 5% of Direct",
     "UNRESOLVED (n=1, contradictory cells)")
hyp(17, "LiteLLM's zero transport errors come from hidden retries",
     "Same race on the real stack: LiteLLM 150/150 OK but race-window requests took median 980 ms vs ~100-185 ms elsewhere",
     "n/a", "Internal retry with backoff", "Hidden duplicate dispatch", "0", "0", "n/a", "Count upstream connections per request", "Direct",
     "Extra channel opens on race-window requests", "CONFIRMED in reproduction (13.6 field logs absent)")
hyp(18, "Exact patternProperties enforcement removes the last false-acceptance class in the authoritative validator",
     "Synthetic suite: 2 false accepts before, 0 after; corpus oracle 188,321/188,321", "n/a", "Validate matching members", "False rejects if regex dialect differs",
     "0", "0", "regex per member when declared", "Synthetic + corpus oracle", "python-jsonschema", "0 disagreements", "IMPLEMENTED")
hyp(19, "Required-first property ordering reduces missing required arguments",
     "No missing-required failures in 13.6 fresh traces", "Qwen/Hermes", "Ordering bias", "Prefix churn", "0", "changes prefix", "rewrite cost",
     "Holdout subset with reordered schemas", "original order", "Fewer missing-required errors", "NOT TESTED (no observed failure)")
hyp(20, "Python-dict JSON output (single quotes) is recoverable by a client-authorized repair",
     "MODEL_INVALID_JSON: 4-6 trajectories per arm wrote Python dict syntax to .json files via write_file content",
     "Qwen2.5-7B", "Model writes repr() instead of json", "Rewriting file content is not authorized", "0", "0", "0", "n/a", "n/a",
     "Only with an explicit client contract", "REJECTED for gateway (would rewrite file contents)")
hyp(21, "Tool-continuation stop after lookup (t01-t03) is MASI-induced",
     "MASI stopped after lookup on t01-t03; Direct also stopped on t03 and continued on t01/t02", "Qwen2.5-7B", "Borderline continuation decision flipped by prompt change",
     "n/a", "0", "0", "0", "Holdout tool_calling family, arms C/D/E", "D", "C < D on tool_calling", "PLAUSIBLE (perturbation, not a tool-history defect)")
hyp(22, "Repeated identical tool calls are a gateway-preventable waste",
     "Fresh: 3-7 repeated identical tool calls per arm (same arguments and same result)", "all", "Model loops", "Blocking legitimate re-checks",
     "small", "0", "small", "Count on holdout captures", "n/a", "Only with client authorization", "MEASURED; not implemented (agent-side decision)")
dump("model_intelligence_hypotheses.json", {"count": len(H), "hypotheses": H})

# ---------------------------------------------------------- register (top 30)
reg = [
    ("Stale-connection replay + dispatch classification", "transport", "IMPLEMENTED", "fdf8784", "6/27 fresh Baton trajectories hit EOF; 2 successes lost"),
    ("Stop unsafe retries of dispatched-unknown requests", "transport", "IMPLEMENTED", "fdf8784", "Fixture D: 600 duplicate executions -> 0"),
    ("Per-backend idle_conn_timeout below upstream keep-alive", "transport", "IMPLEMENTED", "fdf8784", "0 stale events at 800 ms vs 1 s server"),
    ("Failure-conditioned MASI recovery", "model", "IMPLEMENTED (experimental)", "4334c4d", "Offline: +1 vs always-on historical, +1 P12 fresh, avoids 13.6 fresh loss"),
    ("Size-aware memory admission", "resources", "IMPLEMENTED", "2fdc95e", "+70% 1 MiB successes in mixed load"),
    ("patternProperties enforcement", "correctness", "IMPLEMENTED", "1d845b2", "2 false accepts -> 0"),
    ("Runtime-qualified regeneration suppression", "regeneration", "IMPLEMENTED", "24ce8c2", "Removes an unproven determinism assumption"),
    ("Optional content-free transport trace", "observability", "IMPLEMENTED", "fdf8784", "Field EOF attribution needs it"),
    ("Harness: run_python workspace import", "harness", "IMPLEMENTED (live runner)", "7fe994b", "11 import failures per arm"),
    ("Sealed validated holdout + preregistered analysis", "methodology", "IMPLEMENTED", "7fe994b", "13.6 verifier defects in 4/27 tasks"),
    ("Live A-F holdout run", "validation", "PREPARED (needs GPU authorization)", "", "Only live data can promote E"),
    ("Client-authorized tool subsets", "context", "HYPOTHESIS", "", "~18% prompt tokens are unused-tool schemas"),
    ("Final-artifact reminder via client contract", "model", "HYPOTHESIS", "", "Largest failure family (9-10/arm)"),
    ("KV-event cache residency (vLLM ZMQ)", "cache", "HYPOTHESIS (needs ZMQ dependency)", "", "Placement accuracy on multi-replica"),
    ("Two-replica expected-completion routing live test", "routing", "PREPARED", "", "13.5 mechanism never tested live"),
    ("Observation masking (client-authorized)", "context", "HYPOTHESIS", "", "~3% here; larger for long agents"),
    ("Constrained decoding for tool calls (structural tags)", "model", "HYPOTHESIS", "", "No observed malformed calls in 13.6"),
    ("Escape-literal family: no MASI benefit; find another lever", "model", "OPEN", "", "0/16 all modes in P10.7/P12"),
    ("Warm-latency 30-pair protocol", "latency", "PREPARED", "7fe994b", "13.6 cells contradictory"),
    ("Multi-tenant admission fairness run", "resources", "PREPARED", "2fdc95e", "max_tenant_waiters untested under load"),
    ("Streaming MASI recovery", "model", "DEFERRED", "", "Non-streaming only today"),
    ("Session-scoped recovery abstention after a failed recovery", "model", "HYPOTHESIS", "", "Avoids repeated wasted calls on escape-literal tasks"),
    ("Repeated identical tool-call diagnostics", "waste", "MEASURED", "", "3-7 per arm"),
    ("Direct-path proximity on zero-latency mock", "performance", "OPEN", "", "10-30% of Direct throughput locally"),
    ("Race qualification in CI", "quality", "DONE locally", "", "13.6 could not run -race"),
    ("Composio read-only workflows", "integration", "BLOCKED (no account)", "", "15 frozen enterprise tasks"),
    ("Broad hosted model coverage", "coverage", "BLOCKED (spend not authorized)", "", "2 families in 13.6"),
    ("500/1000 concurrency soak", "performance", "OPEN", "", "Not run this phase"),
    ("LiteLLM hidden-retry accounting in comparisons", "methodology", "DONE (fixture)", "", "LiteLLM success masks retries"),
    ("Pin model weights revision", "methodology", "OPEN", "", "13.6 did not pin"),
]
dump("optimization_register.json", {"ranking_basis": "failure frequency, verified waste, evidence, controllability, cost, risk, generality",
                                    "entries": [{"rank": i + 1, "title": t, "area": a, "status": s, "commit": c, "evidence": e} for i, (t, a, s, c, e) in enumerate(reg)]})

# ------------------------------------------------------------ sources
dump("research_source_manifest.json", {"sources": [
    {"topic": "Go net/http retry semantics", "source": "golang/go src/net/http/transport.go (go1.24.7 local, go1.27.0 fetched)", "sha256_go1_27_transport_go": "b3c0ef6ea21d8bfa3d8ee4d6f53e3f5e5982c5d6bfcd14536437adeb214a6933",
     "finding": "POST that was written and then EOFs before a response byte is not retried unless replayable (idempotent method or Idempotency-Key); shouldRetryRequest/mapRoundTripError identical in both versions"},
    {"topic": "vLLM keep-alive", "source": "vLLM VLLM_HTTP_TIMEOUT_KEEP_ALIVE (default 5 s); uvicorn timeout_keep_alive default 5 s", "finding": "Server closes idle connections after 5 s"},
    {"topic": "httpx keep-alive", "source": "httpx docs: Limits.keepalive_expiry default 5.0", "finding": "Direct client expires idle connections at the same 5 s"},
    {"topic": "LiteLLM transport", "source": "litellm/llms/custom_httpx/http_handler.py (retry with new session on connection error); measured LiteLLM 1.112.0", "finding": "Connection errors are retried internally"},
    {"topic": "OpenSSH local forwarding", "source": "OpenSSH 9.6p1 (used in reproduction)", "finding": "Remote close propagates as channel EOF after transport delay"},
    {"topic": "Deterministic inference", "source": "vLLM batch invariance docs (VLLM_BATCH_INVARIANT=1); SGLang --enable-deterministic-inference; LMSYS 2025-09-22 blog", "finding": "Temperature 0 is not deterministic under dynamic batching unless batch-invariant mode is enabled"},
    {"topic": "KV cache events", "source": "vLLM KVEventsConfig / distributed.kv_events (ZMQ publisher, BlockStored/BlockRemoved/AllBlocksCleared, hwm drops)", "finding": "Residency tracking requires a ZMQ consumer and must tolerate drops"},
    {"topic": "Context management", "source": "Lindenbauer et al., The Complexity Trap (arXiv 2508.21433)", "finding": "Observation masking halves cost at equal solve rate on SWE-bench Verified"},
    {"topic": "Tool-call constrained decoding", "source": "vLLM tool_choice=required guided decoding; NVIDIA Dynamo structural tags docs", "finding": "Format guarantees exist; quality effects are model-dependent"},
    {"topic": "Hermes parsing", "source": "vLLM hermes_tool_parser; Qwen docs (hermes parser for Qwen2.5)", "finding": "Arguments are json.dumps of the model's JSON; doubled escapes in the model output survive parsing as literal backslashes"},
]})

# ------------------------------------------------------------ cache
c136 = json.load(open(os.path.join(ROOT, "reports", "phase13.6-real-validation", "evidence", "cache_metrics_delta.json")))
with open(os.path.join(E, "cache_observations.jsonl"), "w") as f:
    for r in c136:
        r.update({"source": "phase13.6 cache_metrics_delta.json (n=1 per arm, WAN tunnel)", "kind": "observed vLLM prefix-cache counter deltas"})
        f.write(json.dumps(r, sort_keys=True) + "\n")
    for l in open(os.path.join(ROOT, "reports", "phase13.6-real-validation", "evidence", "cache_observations.jsonl")):
        r = json.loads(l)
        r.update({"source": "phase13.6 cache_observations.jsonl (earlier 2,730-token cell, n=1)", "kind": "observed latency; usage cached_tokens reported 0"})
        f.write(json.dumps(r, sort_keys=True) + "\n")
    f.write(json.dumps({"kind": "analysis", "finding": "Warm cells contradict each other (Baton 920 vs Direct 537 ms; earlier 274 vs 643 ms); every arm hit 1,184 cached tokens; usage cached_tokens was 0 in every response (vLLM 0.10.2 did not report it), so only /metrics deltas are actual cache evidence",
                        "classification": "UNRESOLVED", "next": "benchmarks/phase13_7/warm_latency.py, 30 interleaved pairs"}) + "\n")

# ------------------------------------------------------------ live hypotheses
holdout_sha = open(os.path.join(ROOT, "benchmarks", "phase13_7", "HOLDOUT_SHA256")).read().strip()
dump("frozen_live_hypotheses.json", {
    "frozen_before_live_data": True, "candidate_code_commit": open("/home/claude/p137/out/final_code_head.txt").read().strip(),
    "holdout_manifest_sha256": holdout_sha, "holdout_tasks": 48, "repetitions": 2,
    "arms": {"A": "Direct vLLM", "B": "LiteLLM 1.112.0", "C": "Phase 13.6 Baton (d2d42d4, MASI experimental)", "D": "Phase 13.7 Baton transparent",
             "E": "Phase 13.7 Baton MASI recover", "F": "Direct with MASI representation applied by the client"},
    "primary": [
        {"id": "L1", "claim": "D has 0 client-visible transport errors and >=95% trajectories identical to A", "test": "count; identity on tool calls, results and usage"},
        {"id": "L2", "claim": "D success non-inferior to A", "test": "Newcombe paired 95% CI lower bound > -0.05 (96 pairs)"},
        {"id": "L3", "claim": "E success non-inferior to A overall", "test": "as L2"},
        {"id": "L4", "claim": "E > D on code_create_multiline", "test": "one-sided exact McNemar p<0.05"},
        {"id": "L5", "claim": "E vs F: automatic recovery matches or beats always-transformed Direct overall", "test": "two-sided exact McNemar, report CI"},
    ],
    "secondary": ["tokens and calls per verified success (bootstrap CI)", "recovery trigger count and outcomes", "warm TTFT median D vs A within 5%",
                  "LiteLLM upstream dispatches vs client requests", "escape-literal family success all arms"],
    "decision_rules": {"promote_recover_to_default": "L1-L4 pass and no family where E < D by more than 1 task",
                       "keep_experimental": "L3 passes but L4 fails", "reject_recover": "L3 fails"},
    "estimated_gpu_minutes": {"preregistered_2_reps": "90-150 on one RTX A4000-class GPU", "minimal_1_rep": "45-75"},
})

# ------------------------------------------------------------ ablations
abl = {"transport": [], "admission": None, "masi": cf, "regeneration": "unit: phase135_regenguard_test (attested 2 calls, unattested varying 4, unattested identical 2)",
       "schema": [r for r in jl("schema_oracle_results.jsonl") if r["set"] == "pnsynth"]}
for f in ["b1_baton.jsonl", "b1_baton_fix.jsonl", "b1_baton_fixidle.jsonl", "b1_abl_off.jsonl", "b1_abl_offidle.jsonl", "rep_base.jsonl", "rep_fix.jsonl", "rep_direct.jsonl", "b1_direct.jsonl", "b1_litellm.jsonl"]:
    if f in real:
        r = real[f]
        abl["transport"].append({k: r.get(k) for k in ("file", "arm", "n", "ok", "errors", "upstream_chat_delta", "baton_physical_attempts_header", "config")})
mix = jl("memory_admission_results.jsonl")
agg = {}
for r in mix:
    if r["class"] in ("agent", "large"):
        cfg = r["target"].rsplit("_r", 1)[0]
        agg.setdefault(cfg + "/" + r["class"], []).append(r["ok"])
abl["admission"] = agg
dump("ablation_results.json", abl)

# ------------------------------------------------------------ scorecard
dump("competitive_scorecard.json", {
    "fresh_13_6_success": fs["success"], "fresh_13_6_baton_off_transport_corrected": fs["baton_off_transport_corrected_success"],
    "historical_13_6_success": {"direct": 1, "litellm": 1, "baton_off": 1, "baton_masi": 15},
    "masi_recovery_offline": {k: {"direct": v["direct_success"], "always_on": v["always_transformed_success"], "recover": v["recovery_success_estimate"], "extra_calls": v["extra_calls"]} for k, v in cf.items()},
    "transport_real_stack_2000": {k: real[k]["errors"] for k in ("rep_direct.jsonl", "rep_base.jsonl", "rep_fix.jsonl") if k in real},
    "litellm_hidden_retries": "confirmed in reproduction (race-window latency 980 ms median)",
    "gateway_throughput_local": "13.7 == 13.6 within noise; 10-30% of Direct on a zero-latency mock (2 vCPU)",
    "live_claims": "none: no live GPU run in 13.7",
})
print("evidence built")
