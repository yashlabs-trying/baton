"""Assemble Q3 machine-readable evidence from frozen local artifacts."""
import json
import os
from collections import Counter, defaultdict

ROOT = r"C:\Users\yashs\baton-qual3"
Q3 = os.path.join(ROOT, "reports", "qualification3")
EV = os.path.join(Q3, "evidence")
AN = os.path.join(EV, "analysis")
os.makedirs(AN, exist_ok=True)


def load(p):
    return json.load(open(os.path.join(ROOT, p), encoding="utf-8"))


reg = load("reports/qualification3/evidence/frozen_registry.json")
pb = load("reports/qualification3/evidence/providerbench_local.json")
perf = load("reports/qualification3/evidence/gateway_performance.json")
q2 = load("reports/qualification3/evidence/analysis/q2_analysis.json")
pairs = load("reports/qualification3/evidence/analysis/paired_task_comparisons.json")
prompt = load("reports/qualification3/evidence/analysis/prompt_equivalence_matrix.json")
live = load("reports/qualification3/evidence/providerbench_live_plan.json")

# provider coverage: definition + protocol + verification + local contract outcomes
cap = defaultdict(lambda: {"pass": 0, "fail": 0, "unsupported": 0, "scenarios": {}})
for r in pb["results"]:
    c = cap[r["provider"]]
    c[r["status"]] = c.get(r["status"], 0) + 1
    c["scenarios"][r["scenario"]] = r["status"]
coverage = []
for p in reg["providers"]:
    c = cap.get(p["name"], {})
    coverage.append({
        **p,
        "status": "contract_verified" if c.get("pass", 0) > 0 and c.get("fail", 0) == 0 else "partial",
        "local_cases": sum(v for k, v in c.items() if k in ("pass", "fail", "unsupported")),
        "local_failures": c.get("fail", 0),
        "unsupported_cases": c.get("unsupported", 0),
        "live_verified": False,
    })
json.dump({"definitions": reg["definitions"], "unique": reg["unique_providers"],
           "registry_sha256": reg["registry_sha256"], "providers": coverage},
          open(os.path.join(EV, "provider_coverage.json"), "w"), indent=1)
json.dump({"generated_from": "providerbench_local.json", "results": pb["results"],
           "summary": {"pass": pb["pass"], "fail": pb["fail"], "unsupported": pb["unsupported"]}},
          open(os.path.join(EV, "provider_capability_results.json"), "w"), indent=1)

# resource consumption
json.dump({"source": "gateway_performance.json", **perf}, open(os.path.join(EV, "resource_consumption.json"), "w"), indent=1)
with open(os.path.join(EV, "performance_samples.jsonl"), "w", encoding="utf-8") as f:
    for r in perf["raw"]:
        f.write(json.dumps(r) + "\n")

# task results and token accounting from frozen Q2 (development-visible)
base = r"C:\Users\yashs\baton-phase6-6\reports\phase66\measurements\gpu2_evidence\q2\results\run_full"
task_rows = []
tok_rows = []
for arm in ["direct_native", "litellm_native", "baton_native", "direct_raw", "baton_raw_noregen", "baton_raw_repair"]:
    p = os.path.join(base, arm + ".jsonl")
    if not os.path.exists(p):
        continue
    for line in open(p, encoding="utf-8"):
        if not line.strip():
            continue
        r = json.loads(line)
        u = r.get("usage") or {}
        task_rows.append({"evidence_class": "q2_development_visible", "arm": arm, "task_id": r["task_id"],
                          "domain": r.get("domain"), "difficulty": r.get("difficulty"),
                          "success": r.get("success"), "reason": r.get("reason"),
                          "turns": r.get("turns"), "tool_calls": r.get("tool_calls"),
                          "errors": r.get("errors"), "usage_source": r.get("usage_sources")})
        tok_rows.append({"evidence_class": "q2_development_visible", "arm": arm, "task_id": r["task_id"],
                         "prompt_tokens": u.get("prompt_tokens"), "completion_tokens": u.get("completion_tokens"),
                         "total_tokens": u.get("total_tokens"), "usage_source": r.get("usage_sources"),
                         "success": r.get("success")})
with open(os.path.join(EV, "task_results.jsonl"), "w", encoding="utf-8") as f:
    for r in task_rows:
        f.write(json.dumps(r) + "\n")
with open(os.path.join(EV, "token_accounting.jsonl"), "w", encoding="utf-8") as f:
    for r in tok_rows:
        f.write(json.dumps(r) + "\n")

json.dump(pairs, open(os.path.join(EV, "task_comparisons.json"), "w"), indent=1)
json.dump(q2["failure_taxonomy"], open(os.path.join(EV, "failure_taxonomy.json"), "w"), indent=1)
json.dump({"state": "NOT_TESTED", "reason": "No GPU authorization and no GPU activation.",
           "manifest": "q3_gpu_manifest.json", "tasks": 160,
           "note": "Parser replay and upstream replay require GPU/backend output capture."},
          open(os.path.join(EV, "parser_replay_results.jsonl"), "w"), indent=1)
json.dump({"state": "NOT_TESTED", "reason": "No GPU authorization.",
           "planned_arms": ["direct_native", "litellm_native", "baton_native", "direct_raw", "baton_raw"]},
          open(os.path.join(EV, "recovery_events.jsonl"), "w"), indent=1)

# live evidence: empty with explicit status
json.dump({"state": "NOT_TESTED", "paid_calls": 0, "reason": "No credentials/authorization.",
           "plan": "providerbench_live_plan.json"},
          open(os.path.join(EV, "live_api_results.jsonl"), "w"), indent=1)
json.dump({"currency": "USD", "estimated": 0.0, "confirmed_billed": 0.0, "paid_calls": 0,
           "budget_usd": 5.0, "authorized": False},
          open(os.path.join(EV, "spending_ledger.json"), "w"), indent=1)
json.dump({"phases": {
    "local_qualification_preparation_hours": 2.5,
    "deep_offline_forensics_hours": 1.0,
    "live_api_hours": 0.0, "gpu_provisioning_hours": 0.0, "gpu_execution_hours": 0.0,
    "offline_analysis_hours": 0.5},
    "measurement": "estimated from work log, not wall-clock instrumented",
    "hard_limits": {"campaign_hours": 5, "gpu_minutes": 90, "api_usd": 5}},
          open(os.path.join(EV, "runtime_budget.json"), "w"), indent=1)

# first divergence matrix from paired comparison rows
fd = []
for row in pairs:
    if row.get("first_divergence") and row["first_divergence"] != "none_at_outcome":
        fd.append({"task_id": row["task"], "first_divergence": row["first_divergence"],
                   "causal_confidence": row.get("causal_confidence"),
                   "baton_success": row["baton_native"]["success"],
                   "litellm_success": row["litellm_native"]["success"],
                   "baton_args_class": row["baton_native"]["args_class"],
                   "litellm_args_class": row["litellm_native"]["args_class"]})
json.dump(fd, open(os.path.join(EV, "first_divergence_matrix.json"), "w"), indent=1)

# upstream request captures from controlled probes (local, synthetic)
caps = []
for name, path in [
    ("litellm_direct_escape", "tools/qual3/litellm_1_111_1_escape_probe.json"),
    ("litellm_proxy_escape", "tools/qual3/litellm_1_111_1_proxy_escape.json"),
    ("request_equivalence", "tools/qual3/litellm_1_111_1_request_equivalence.json")]:
    p = os.path.join(ROOT, path)
    if os.path.exists(p):
        caps.append({"probe": name, "evidence_class": "local_controlled_1_111_1", "data": load(path)})
with open(os.path.join(EV, "upstream_request_captures.jsonl"), "w", encoding="utf-8") as f:
    for c in caps:
        f.write(json.dumps(c) + "\n")

# root causes + opportunities (evidence-linked; no invented effects)
root_causes = [
    {"id": "RC-01", "weakness": "Q2 LiteLLM native advantage unexplained",
     "first_divergence": "assistant tool arguments escaping (24 tasks)", "confidence": "UNRESOLVED",
     "evidence": "transcripts 0/24 vs 23/24; LiteLLM 1.111.1 direct/proxy preserve escapes; prompt null/missing identical",
     "impact": "up to +23 tasks of 30-task gap, causal mechanism unproven"},
    {"id": "RC-02", "weakness": "raw path gateway errors", "frequency": "4/160 Q2 raw",
     "first_divergence": "tool validation / incomplete envelope", "confidence": "STRONG",
     "evidence": "Q2 errors q2_fix_052/060/063/context_154", "impact": "safety rejection + task failure"},
    {"id": "RC-03", "weakness": "repair inert", "frequency": "0 fixes / 0 regressions Q2",
     "confidence": "CONFIRMED on Q2 corpus", "evidence": "repair arm identical",
     "impact": "maintenance cost without measured task benefit"},
    {"id": "RC-04", "weakness": "large-body cost", "first_divergence": "request decode/re-encode",
     "confidence": "CONFIRMED", "evidence": "4 MiB prepare 0.6 ms vs full re-encode ~60 ms",
     "impact": "adds ~60 ms and 20–46 MB if fast path is missed"},
    {"id": "RC-05", "weakness": "LiteLLM proxy resource cost", "confidence": "CONFIRMED",
     "evidence": "20.2 ms / ~600 MB vs 0.81 ms / 34–61 MB", "impact": "gateway-specific loss for LiteLLM"},
    {"id": "RC-06", "weakness": "Anthropic/Bedrock structured output unsupported",
     "confidence": "CONFIRMED", "evidence": "2 explicit unsupported cases", "impact": "capability gap, not corruption"},
    {"id": "RC-07", "weakness": "no live/GPU Q3 evidence", "confidence": "CONFIRMED",
     "evidence": "0 live verified, 0 GPU runs", "impact": "championship blocked"},
]
json.dump(root_causes, open(os.path.join(EV, "root_causes.json"), "w"), indent=1)

opps = [
    {"id": "OP-01", "area": "agent", "opportunity": "resolve Q2 escaping mechanism with byte capture",
     "controllable_by_baton": "partly", "validation": "GPU replay", "priority": "P0"},
    {"id": "OP-02", "area": "agent", "opportunity": "test encoded history on Qwen; keep profile-scoped",
     "evidence": "Q2 ablation +17.5 pp on 80 tasks", "controllable_by_baton": "yes", "priority": "P0"},
    {"id": "OP-03", "area": "reliability", "opportunity": "fix undeclared-tool and incomplete raw envelopes",
     "evidence": "4 Q2 raw errors", "priority": "P0"},
    {"id": "OP-04", "area": "compatibility", "opportunity": "live-verify representative providers",
     "evidence": "0 live verified", "priority": "P0"},
    {"id": "OP-05", "area": "efficiency", "opportunity": "avoid full decode when fast path ineligible",
     "evidence": "~60 ms at 4 MiB", "priority": "P1"},
    {"id": "OP-06", "area": "reliability", "opportunity": "remove/limit inert repair if no natural benefit",
     "evidence": "0 fixes/0 regressions", "priority": "P1"},
    {"id": "OP-07", "area": "context", "opportunity": "real context-pressure ladder at 25/50/75/90%",
     "evidence": "Q1 context tasks only ~323 tokens", "priority": "P1"},
    {"id": "OP-08", "area": "sessions", "opportunity": "session load test with SQLite under concurrency",
     "evidence": "RecordTurn ~0.2 ms; no c=64 session load", "priority": "P1"},
    {"id": "OP-09", "area": "infra", "opportunity": "reproducible Linux build without x/sys substitution",
     "evidence": "bundle caveat", "priority": "P1"},
    {"id": "OP-10", "area": "observability", "opportunity": "per-stage divergence IDs and capture hashes",
     "evidence": "Q2 lacked upstream captures", "priority": "P1"},
]
json.dump(opps, open(os.path.join(EV, "optimization_opportunities.json"), "w"), indent=1)

score = load("reports/qualification3/SCORECARD.json")
json.dump(score, open(os.path.join(EV, "competitive_scorecard.json"), "w"), indent=1)
json.dump({"verdict": "local_qualified_championship_not_ready",
           "live_verified_providers": 0, "gpu_tasks_executed": 0,
           "reasons": ["no Q3 live/GPU evidence", "Q2 LiteLLM cause unresolved",
                       "Q2 raw reliability defects", "no 10% inference-efficiency support"]},
          open(os.path.join(EV, "final_verdict.json"), "w"), indent=1)

json.dump({"schema": 1, "candidate_source": "c30a255", "artifacts": "3796f68",
           "branch": "qualification/round3-unified", "foundation": "81d38f4",
           "phase7": "b8bf927", "registry_sha256": reg["registry_sha256"],
           "q3_manifest_sha256": "282234B92D951D3C95174CFD4A32931108E121475FAACBDA2D35718013F9DCCE",
           "bundle_sha256": "a7fdd8c646fcd3d9c5b47803a096ad5e650d03fd55586b753559b1d4005c0c68",
           "production_source_frozen": True},
          open(os.path.join(EV, "qualification_manifest.json"), "w"), indent=1)
json.dump({"os": "Windows 11 + WSL2 Ubuntu", "go_windows": "go1.27.0 windows/amd64",
           "go_linux": "go1.27.0 linux/amd64", "cpu": "Intel Core i5-1155G7",
           "litetllm": "1.111.1", "litetllm_historical": "1.83.14",
           "race_caveat": "x/sys v0.47.0 build-only substitution",
           "gpu": "not provisioned", "commands": ["go test ./...", "go test ./tests/providerconformance/ -count=1",
           "go run ./benchmarks/providerbench -profile local", "go run ./tools/qual3/registry_export"]},
          open(os.path.join(EV, "reproducibility_manifest.json"), "w"), indent=1)

print("evidence assembled")
