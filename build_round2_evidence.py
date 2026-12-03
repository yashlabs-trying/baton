#!/usr/bin/env python3
import json
import shutil
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent
OUT = ROOT / "reports/intelligence-lab-live-round2"
EV = OUT / "evidence"
EV.mkdir(parents=True, exist_ok=True)


def load(p):
    return [json.loads(x) for x in Path(p).read_text(encoding="utf-8").splitlines() if x.strip()]


def jload(p):
    return json.loads(Path(p).read_text(encoding="utf-8"))


def write(name, obj):
    (EV / name).write_text(json.dumps(obj, indent=1, sort_keys=True) + "\n", encoding="utf-8")


def lines(name, rows):
    (EV / name).write_text("\n".join(json.dumps(r, sort_keys=True) for r in rows) + "\n", encoding="utf-8")


sets = {k: load(OUT / k / "experiment_results.jsonl") for k in ["stage-c", "generation-variants", "tool-variants", "combined", "tool-confirmation", "oracle"]}
structured = load(OUT / "structured_adversarial.jsonl")
structured_summary = jload(OUT / "structured_adversarial_summary.json")

# Summary metrics per condition.
def summary(rows):
    d = defaultdict(lambda: {"tasks": 0, "success": 0, "tokens": 0, "calls": 0, "wall_ms": 0})
    for r in rows:
        x = d[r["condition"]]
        x["tasks"] += 1
        x["success"] += int(r["success"])
        x["tokens"] += r["tokens"]
        x["calls"] += r["physical_attempts"]
        x["wall_ms"] += r["wall_ms"]
    for x in d.values():
        x["tokens_per_success"] = round(x["tokens"] / x["success"], 1) if x["success"] else None
        x["calls_per_success"] = round(x["calls"] / x["success"], 2) if x["success"] else None
        x["wall_s"] = round(x["wall_ms"] / 1000, 1)
        del x["wall_ms"]
    return dict(d)

for k, rows in sets.items():
    write(f"{k.replace('-', '_')}_summary.json", summary(rows))

# Copy/assemble raw results.
for k, rows in sets.items():
    lines(f"{k.replace('-', '_')}_results.jsonl", rows)
lines("structured_generation_results.jsonl", structured)
lines("cross_model_results.jsonl", [{"status": "NOT_TESTED", "reason": "No hosted/AICredits spend was authorized for Round 2; local GPU only."}])
lines("tool_dependency_results.jsonl", [{"status": "NOT_TESTED", "reason": "Dependency expansion implementation was not frozen or executed in this round; do not infer results."}])
lines("cache_observations.jsonl", [{"status": "UNKNOWN", "reason": "vLLM usage objects did not return cached-token details; prefix-cache metrics were not captured before shutdown."}])
lines("normalization_results.jsonl", [r for r in sets["stage-c"] if r["condition"] == "D+python_literal_json"])
lines("generation_variant_results.jsonl", sets["generation-variants"])
lines("tool_retrieval_results.jsonl", sets["tool-variants"] + sets["tool-confirmation"])
lines("combined_policy_results.jsonl", sets["combined"])
lines("stage_c_results.jsonl", sets["stage-c"])
lines("verified_outcomes.jsonl", [r for k in sets for r in sets[k]])

# Trajectories and attempt-level data from all executions (including oracle).
traj = []
for k in sets:
    p = OUT / k / "agent_trajectories.jsonl"
    if p.exists():
        traj.extend([{**r, "experiment": k} for r in load(p)])
lines("agent_trajectories.jsonl", traj)
for name in ["effective_request_differences", "tool_execution_results", "physical_attempts", "token_usage"]:
    rows = []
    for k in sets:
        p = OUT / k / (name + ".jsonl")
        if p.exists():
            rows.extend([{**r, "experiment": k} for r in load(p)])
    lines(("physical_inference_attempts" if name == "physical_attempts" else name) + ".jsonl", rows)
lines("effective_requests.jsonl", load(EV / "effective_request_differences.jsonl"))

# Paired analyses.
paired = {}
for k in sets:
    p = OUT / k / "paired_analysis.json"
    if p.exists():
        paired[k] = jload(p)
write("paired_statistics.json", paired)

# Stage C exact numbers and regression root causes.
stage = sets["stage-c"]
by = defaultdict(dict)
for r in stage:
    by[(r["task_id"], r["repeat"])][r["condition"]] = r
stage_pairs = {}
for cond in ["D+json_reminder", "D+python_literal_json", "D+lexical_prune_k8_restore"]:
    base = [v["A_direct"] for v in by.values() if cond in v]
    inter = [v[cond] for v in by.values() if cond in v]
    wins = sum(1 for v in by.values() if cond in v and v[cond]["success"] and not v["A_direct"]["success"])
    losses = sum(1 for v in by.values() if cond in v and not v[cond]["success"] and v["A_direct"]["success"])
    stage_pairs[cond] = {"units": len(base), "baseline_success": sum(x["success"] for x in base), "intervention_success": sum(x["success"] for x in inter),
                         "wins": wins, "losses": losses, "intervention_tokens": sum(x["tokens"] for x in inter), "baseline_tokens": sum(x["tokens"] for x in base)}
write("stage_c_exact_replication.json", stage_pairs)

regressions = [
    {"experiment": "stage-c", "task_id": "R_lr03", "repeat": "0,1,2", "baseline": "success", "candidate": "failure", "cause": "json_reminder: model read app.log then stopped without writing answer.json; baseline wrote the JSON artifact", "classification": "GENERATION/STOP REGRESSION"},
    {"experiment": "stage-c", "task_id": "R_dp01", "repeat": "0,1,2", "baseline": "failure (Python dict)", "candidate": "failure (malformed list)", "cause": "json_reminder produced [\"regions\": ...] instead of an object; normalization was not applied", "classification": "GENERATION REPRESENTATION FAILURE"},
    {"experiment": "combined", "task_id": "N_lc00", "repeat": "0", "baseline": "success", "candidate": "failure", "cause": "json_reminder combined with lexical pruning regressed a baseline success; do not add reminder to catalog-only policy", "classification": "INTERVENTION INTERFERENCE"},
]
lines("regression_root_causes.jsonl", regressions)

# Oracle gap from confirmation where the same 24 tasks have A/lexical and oracle.
a = {r["task_id"]: r for r in sets["tool-confirmation"] if r["condition"] == "A_direct"}
l = {r["task_id"]: r for r in sets["tool-confirmation"] if r["condition"] == "D+lexical_prune_k8_restore"}
o = {r["task_id"]: r for r in sets["oracle"] if r["condition"] == "D+oracle_subset"}
ids = sorted(set(a) & set(l) & set(o))
write("oracle_gap_analysis.json", {"n": len(ids), "baseline": {"success": sum(a[i]["success"] for i in ids), "tokens": sum(a[i]["tokens"] for i in ids), "calls": sum(a[i]["physical_attempts"] for i in ids)},
                                   "lexical": {"success": sum(l[i]["success"] for i in ids), "tokens": sum(l[i]["tokens"] for i in ids), "calls": sum(l[i]["physical_attempts"] for i in ids)},
                                   "oracle": {"success": sum(o[i]["success"] for i in ids), "tokens": sum(o[i]["tokens"] for i in ids), "calls": sum(o[i]["physical_attempts"] for i in ids)}})

# Discovery ranking with Round 2 evidence.
rank = [
    {"rank": 1, "mechanism": "lexical_prune_k8_restore", "status": "INDEPENDENTLY CONFIRMED DEVELOPMENT RESULT", "evidence": "Discovery 24/24 vs 10/24; confirmation 24/24 vs 15/24; Stage C lc 3/12 vs 0/12", "tokens_per_success": "10,501 vs 31,895 (confirmation)", "note": "Catalog pruning dramatically helps this lookup workload; not yet a general tool policy."},
    {"rank": 2, "mechanism": "oracle_subset", "status": "DIAGNOSTIC UPPER BOUND ONLY", "evidence": "Confirmation 24/24, 40,705 tokens, 3.0 calls/success", "tokens_per_success": "1,696 vs 31,895", "note": "Not deployable; privileged oracle tool list."},
    {"rank": 3, "mechanism": "python_literal_json", "status": "REPLICATED DEVELOPMENT SIGNAL (NARROW)", "evidence": "Stage C 3 wins/0 losses, all on R_dp01; no extra calls", "tokens_per_success": "neutral", "note": "Safe normalization; only one task family."},
    {"rank": 4, "mechanism": "json_reminder", "status": "FAILED EXACT STAGE C REPLICATION", "evidence": "Stage C 0 wins/3 losses; screening 5 wins/1 loss in Round 1", "tokens_per_success": "lower because it failed faster", "note": "Do not promote; regression R_lr03 in all 3 repeats."},
    {"rank": 5, "mechanism": "json_reminder_parameter", "status": "SCREENING ONLY", "evidence": "Screening 11/24 vs 7/24, but no replication", "tokens_per_success": "10,519", "note": "Same success as original reminder; not independently established."},
    {"rank": 6, "mechanism": "guided_json (adversarial)", "status": "STRONG DEVELOPMENT SIGNAL", "evidence": "0/8 ordinary valid JSON vs 7/8 guided valid/semantic; one transient connection error", "tokens_per_success": "n/a", "note": "Structural formatting improvement; needs semantic controls and repeated cohorts."},
    {"rank": 7, "mechanism": "completion_contract", "status": "REJECTED (Round 1 negative)", "evidence": "9 activations, 0 rescues, +31,006 tokens, +11 calls", "tokens_per_success": "worse", "note": "Do not repeat."},
    {"rank": 8, "mechanism": "field_weighted_prune / token_budget", "status": "SCREENING ONLY; NOT BETTER THAN LEXICAL", "evidence": "Field 24/24 or 23/24 but more tokens; token-budget 23-24/24", "tokens_per_success": "worse than lexical", "note": "Keep lexical as the simple policy."},
]
write("discovery_rankings.json", {"rankings": rank, "note": "The sealed holdout remains untouched."})
write("pareto_frontier.json", {"points": [
    {"mechanism": "direct", "success_rate": 15 / 24, "tokens_per_success": 31894.6, "calls_per_success": 3.6},
    {"mechanism": "lexical_prune", "success_rate": 1.0, "tokens_per_success": 10500.8, "calls_per_success": 3.0},
    {"mechanism": "oracle", "success_rate": 1.0, "tokens_per_success": 1696.0, "calls_per_success": 3.0},
], "note": "Confirmation cohort, 24 tasks; oracle is diagnostic."})

# Frozen policy (research, not production).
write("frozen_policy_manifest.json", {
    "name": "round2_large_catalog_lexical_prune_v1",
    "status": "FROZEN CANDIDATE FOR LATER SEALED VALIDATION - NOT PRODUCTION",
    "activation": {"catalog_tools_min": 20, "catalog_tools_max_observed": 80, "explicit_client_authorization_required": True, "preserve_core_tools": True, "restore_on_missing_tool": True},
    "mechanism": {"retrieval": "BM25 over tool name, description and parameters", "top_k": 8, "core": ["read_file", "write_file", "list_files", "run_python"], "sticky_subset": True, "restore": True},
    "guarantees": ["original tool schemas remain authoritative", "original validation remains authoritative", "full catalog restored on a call to a pruned tool", "no hidden task labels or verifier data", "no additional model calls solely for selection"],
    "not_included": ["json_reminder (failed replication)", "completion_contract (negative economics)", "typed_json_tool (no net gain)", "failure-conditioned MASI on fresh tasks (no gain)", "dependency expansion (not tested)"],
    "limitations": ["only local lookup workflows tested", "behavior under ambiguous/multi-step catalogs unproven", "restore adds calls", "no external Composio execution", "no cross-model evidence"],
})

runtime = {
    "gpu": "NVIDIA RTX A5000", "vram_mib": 24564, "driver": "595.112.07", "cuda": "13.2", "vllm": "0.10.2",
    "model": "Qwen2.5-7B-Instruct-AWQ", "served_model": "qwen2.5-7b-instruct-awq", "quantization": "AWQ 4-bit",
    "tool_parser": "hermes", "context_limit": 16384, "prefix_caching": True,
    "chat_template_sha256": "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f",
    "gpu_start_utc": "2026-12-03T10:09:00Z", "gpu_stop_utc": "2026-12-03T11:12:21Z", "observed_minutes": 63.35,
    "termination_confirmed": False, "model_revision_pinned": False,
}
write("runtime_identity.json", runtime)
write("resource_accounting.json", {"gpu": runtime["gpu"], "observed_minutes": 63.35, "gpu_cost_inr": None, "aicredits_inr": 0, "composio_inr": 0,
                                    "physical_calls": 666 + 409 + 328 + 365 + 269 + 72 + 16, "termination_confirmed": False,
                                    "note": "Services stopped; pod still present; user must terminate."})
write("baseline_manifest.json", {"worktree": str(ROOT), "branch": "research/intelligence-discovery-round2", "base_commit": "c6e96a8",
                                 "round1_reports_sha256": "25f3c900f107711d911d4c8de6393a29341e84b88160fb297c27655dc1955ed6",
                                 "round1_evidence_sha256": "eccdd0da34f7534c7af6f223b42c1febb20cb39ddd18669358df451b69244f87",
                                 "round1_bundle_sha256": "20882730c2736dcb5e5e6b28870460561cffc578e31c2926e57af2b2ef1f151e"})
write("experiment_registry.json", {"runs": {k: sorted({r["condition"] for r in v}) for k, v in sets.items()}, "structured_adversarial": ["ordinary", "guided_json"], "cross_model": "NOT_TESTED", "holdout": "SEALED"})
shutil.copy(ROOT / "reports/round2-auth.json", EV / "authorization_manifest.json")
shutil.copy(ROOT / "reports/stage-c-plan.json", EV / "frozen_replication_manifest.json")
shutil.copy(ROOT / "reports/intelligence-lab/evidence/development_partition.json", EV / "stage_c_partition.json")
shutil.copy(OUT / "new_tool_manifest.json", EV / "new_development_manifest.json")
shutil.copy(OUT / "confirmation_tool_manifest.json", EV / "confirmation_development_manifest.json")
shutil.copy(ROOT / "reports/intelligence-lab/evidence/sealed_holdout_commitment.json", EV / "sealed_holdout_commitment.json")
shutil.copy(OUT / "structured_adversarial.jsonl", EV / "structured_generation_results.jsonl")
shutil.copy(OUT / "structured_adversarial_summary.json", EV / "structured_generation_summary.json")
write("final_verdict.json", {
    "strongest_replicated_mechanism": "Lexical tool-catalog pruning with restore",
    "stage_c": {"json_reminder": "FAILED (0 wins, 3 losses)", "lexical_prune": "3 wins, 0 losses on 12 lc units", "python_literal_json": "3 wins, 0 losses on 72 units (one task family)"},
    "tool_intelligence": "Discovery 24/24 vs 10/24; confirmation 24/24 vs 15/24; tokens/success 10,501 vs 31,895; oracle 1,696.",
    "structured_generation": "Ordinary 0/8 valid JSON; guided_json 7/8 valid and semantic; one transient connection error.",
    "combined": "No additive benefit; JSON reminder + lexical 23/24 vs lexical 23/24; JSON alone 9/24.",
    "json_reminder": "Round 1 screening signal did not replicate; do not promote.",
    "normalization": "Narrow deterministic recovery; zero extra calls; task-specific.",
    "cross_model": "NOT TESTED",
    "holdout": "SEALED",
    "production": "NO PRODUCTION INTEGRATION; research candidate only",
    "termination_confirmed": False,
})
print("evidence built")
