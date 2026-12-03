#!/usr/bin/env python3
"""Build live-round-1 evidence and concise reports from captured episodes."""
import json
import shutil
from collections import Counter, defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent
MAIN = ROOT / "reports/intelligence-lab-live-round1"
GW = ROOT / "reports/intelligence-lab-live-round1-gateway"
OUT = ROOT / "reports/intelligence-lab-live-round1"
EV = OUT / "evidence"
EV.mkdir(parents=True, exist_ok=True)


def load(path):
    return [json.loads(x) for x in path.read_text(encoding="utf-8").splitlines() if x.strip()]


def write_json(name, obj):
    (EV / name).write_text(json.dumps(obj, indent=1, sort_keys=True) + "\n", encoding="utf-8")


def write_lines(name, rows):
    (EV / name).write_text("\n".join(json.dumps(r, sort_keys=True) for r in rows) + "\n", encoding="utf-8")


main_rows = load(MAIN / "experiment_results.jsonl")
gw_rows = load(GW / "experiment_results.jsonl")
main_traj = load(MAIN / "agent_trajectories.jsonl")
gw_traj = load(GW / "agent_trajectories.jsonl")
main_outcomes = load(MAIN / "verified_outcomes.jsonl")
gw_outcomes = load(GW / "verified_outcomes.jsonl")
main_attempts = load(MAIN / "physical_attempts.jsonl")
gw_attempts = load(GW / "physical_attempts.jsonl")
main_tools = load(MAIN / "tool_execution_results.jsonl")
gw_tools = load(GW / "tool_execution_results.jsonl")
main_edits = load(MAIN / "effective_request_differences.jsonl")
gw_edits = load(GW / "effective_request_differences.jsonl")

# The first gateway run lacked the lab adapter key and every B/C/E call was a 401.
invalid_gateway = [r for r in main_rows if r["condition"] in {"B_litellm", "C_baton_transparent", "E_baton_masi_recover"}]
d_rows = [r for r in main_rows if r["condition"].startswith("D+")]
# A/B/C/E come from the corrected rerun.  D rows come from the main run.
valid = [{**r, "source_run": "corrected_gateway"} for r in gw_rows] + [{**r, "source_run": "main"} for r in d_rows]
write_lines("actual_experiment_results.jsonl", valid)
write_lines("invalid_gateway_auth_run.jsonl", invalid_gateway)

# Combine trajectory and outcome evidence; D conditions from main, A/B/C/E from gateway.
traj = [{**r, "source_run": "corrected_gateway"} for r in gw_traj] + [{**r, "source_run": "main"} for r in main_traj if r.get("arm", "").startswith("D+")]
outcomes = [{**r, "source_run": "corrected_gateway"} for r in gw_outcomes] + [{**r, "source_run": "main"} for r in main_outcomes if r.get("arm", "").startswith("D+")]
attempts = [{**r, "source_run": "corrected_gateway"} for r in gw_attempts] + [{**r, "source_run": "main"} for r in main_attempts if r.get("arm", "").startswith("D+")]
tools = [{**r, "source_run": "corrected_gateway"} for r in gw_tools] + [{**r, "source_run": "main"} for r in main_tools if r.get("arm", "").startswith("D+")]
edits = [{**r, "source_run": "corrected_gateway"} for r in gw_edits] + [{**r, "source_run": "main"} for r in main_edits if r.get("arm", "").startswith("D+")]
write_lines("agent_trajectories.jsonl", traj)
write_lines("verified_outcomes.jsonl", outcomes)
write_lines("physical_inference_attempts.jsonl", attempts)
write_lines("tool_execution_results.jsonl", tools)
write_lines("effective_requests.jsonl", edits)
responses = []
for t in traj:
    msgs = t.get("messages") or []
    responses.append({"task_id": t.get("task_id"), "arm": t.get("arm"), "condition": t.get("condition"), "source_run": t.get("source_run"),
                      "assistant_messages": [m for m in msgs if m.get("role") == "assistant"][-4:],
                      "success": t.get("success")})
write_lines("model_responses.jsonl", responses)

summary = defaultdict(lambda: {"tasks": 0, "success": 0, "tokens": 0, "prompt_tokens": 0, "completion_tokens": 0,
                               "calls": 0, "wall_ms": 0, "cached_tokens": 0})
for r in valid:
    s = summary[r["condition"]]
    s["tasks"] += 1
    s["success"] += int(r["success"])
    s["tokens"] += r["tokens"]
    s["calls"] += r["physical_attempts"]
    s["wall_ms"] += r["wall_ms"]
for r in (gw_outcomes + main_outcomes):
    pass
for r in (gw_attempts + main_attempts):
    if r.get("arm") in summary:
        summary[r["arm"]]["prompt_tokens"] += r.get("prompt_tokens") or 0
        summary[r["arm"]]["completion_tokens"] += r.get("completion_tokens") or 0
        summary[r["arm"]]["cached_tokens"] += r.get("cached_tokens") or 0
for k, v in summary.items():
    v["tokens_per_success"] = round(v["tokens"] / v["success"], 3) if v["success"] else None
    v["calls_per_success"] = round(v["calls"] / v["success"], 3) if v["success"] else None
    v["wall_s"] = round(v["wall_ms"] / 1000, 3)
    v.pop("wall_ms")
write_json("token_usage_summary.json", dict(summary))
write_lines("token_usage.jsonl", [{"condition": k, **v} for k, v in summary.items()])

# Exact per-condition matched baseline economics (A from the corrected run).
A = {r["task_id"]: r for r in gw_rows if r["condition"] == "A_direct"}
economics = {}
for cond, rows in ((r["condition"], [x for x in valid if x["condition"] == r["condition"]]) for r in valid):
    pass
by_cond = defaultdict(list)
for r in valid:
    by_cond[r["condition"]].append(r)
for cond, rows in by_cond.items():
    if cond == "A_direct":
        continue
    base = [A[r["task_id"]] for r in rows if r["task_id"] in A]
    economics[cond] = {"n": len(rows), "success": sum(x["success"] for x in rows), "baseline_success": sum(x["success"] for x in base),
                       "tokens": sum(x["tokens"] for x in rows), "baseline_tokens": sum(x["tokens"] for x in base),
                       "calls": sum(x["physical_attempts"] for x in rows), "baseline_calls": sum(x["physical_attempts"] for x in base),
                       "tokens_per_success": round(sum(x["tokens"] for x in rows) / max(1, sum(x["success"] for x in rows)), 1),
                       "baseline_tokens_per_success": round(sum(x["tokens"] for x in base) / max(1, sum(x["success"] for x in base)), 1),
                       "paired_units": len(base)}
write_json("intervention_economics.json", economics)

pa = json.loads((MAIN / "paired_analysis.json").read_text(encoding="utf-8")) if (MAIN / "paired_analysis.json").exists() else []
gpa = json.loads((GW / "paired_analysis.json").read_text(encoding="utf-8")) if (GW / "paired_analysis.json").exists() else []
write_json("paired_comparisons.json", {"interventions_vs_direct": [x for x in pa if x["arm"].startswith("D+")], "gateway_vs_direct_corrected": gpa})

# Native guided JSON screen.
jc = load(MAIN / "evidence/json_constrained.jsonl") if (MAIN / "evidence/json_constrained.jsonl").exists() else []
jcs = json.loads((MAIN / "evidence/json_constrained_summary.json").read_text()) if (MAIN / "evidence/json_constrained_summary.json").exists() else {}
write_lines("constrained_generation.jsonl", jc)
write_json("constrained_generation_summary.json", jcs)

# Failure taxonomy and negative results. The 401 run is an operational configuration failure, not model evidence.
neg = []
neg.append({"mechanism": "corrected gateway arms", "result": "parity", "detail": "A/B/C/E all 8/28; 0 intervention wins and 0 baseline wins after adapter key fix"})
neg.append({"mechanism": "completion_contract", "result": "NO MEASURABLE BENEFIT", "detail": "8/28 baseline and 8/28 intervention; 9 policy activations; +31,006 tokens, +11 physical calls"})
neg.append({"mechanism": "typed_json_tool", "result": "NO MEASURABLE BENEFIT", "detail": "8/24 vs 7/24 baseline; 7 wins but 6 losses; +26,215 tokens, +8 calls"})
neg.append({"mechanism": "native_constrained_generation", "result": "NO MEASURABLE BENEFIT", "detail": "ordinary 8/8 valid JSON, 6/8 semantic; guided_json 8/8 valid, 6/8 semantic; 1,025 tokens each"})
neg.append({"mechanism": "failure-conditioned MASI on fresh partition", "result": "NO MEASURABLE BENEFIT", "detail": "E_baton_masi_recover 8/28, parity with Direct; historical MASI effect is task-specific"})
neg.append({"mechanism": "initial gateway arm configuration", "result": "HARNESS CONFIGURATION FAILURE", "detail": "B/C/E were 401 because the lab adapter used EMPTY key; 28 invalid calls per arm, excluded and rerun with local key"})
write_lines("negative_results.jsonl", neg)

# Discoveries and ranking.
rank = [
    {"rank": 1, "mechanism": "json_reminder", "label": "PROMISING SCREENING RESULT", "success": "11/24 vs 7/24", "diff": "+16.7 pp", "p": 0.21875, "tokens_per_success": "9,077 vs 13,846", "calls_per_success": "6.36 vs 9.57", "limitation": "prompt/tool-description change; only 24 paired tasks; CI crosses zero; no replication"},
    {"rank": 2, "mechanism": "lexical_prune_k8_restore", "label": "PROMISING SCREENING RESULT", "success": "4/4 vs 2/4", "diff": "+50 pp", "p": 0.5, "tokens_per_success": "14,981 vs 26,172", "calls_per_success": "3.0 vs 4.0", "limitation": "only 4 large-catalog tasks; restore path; not a deployable policy yet"},
    {"rank": 3, "mechanism": "oracle_subset", "label": "DIAGNOSTIC UPPER BOUND ONLY", "success": "4/4 vs 2/4", "diff": "+50 pp", "p": 0.5, "tokens_per_success": "1,634 vs 26,172", "calls_per_success": "3.0 vs 4.0", "limitation": "oracle tool list; not deployable"},
    {"rank": 4, "mechanism": "compact_schemas", "label": "NO MEASURABLE TOKEN SAVING IN SCREEN", "success": "3/4 vs 2/4", "diff": "+25 pp", "p": 1.0, "tokens_per_success": "29,953 vs 26,172", "calls_per_success": "3.33 vs 4.0", "limitation": "4 tasks; more tokens per success in this cohort"},
    {"rank": 5, "mechanism": "python_literal_json", "label": "PROMISING SCREENING RESULT", "success": "8/24 vs 7/24", "diff": "+4.2 pp", "p": 1.0, "tokens_per_success": "12,119 vs 13,846", "calls_per_success": "8.38 vs 9.57", "limitation": "one recovery; 4 literal rewrites, 3 still semantically wrong; zero extra inference but tiny effect"},
    {"rank": 6, "mechanism": "native guided JSON", "label": "NO MEASURABLE BENEFIT", "success": "6/8 vs 6/8 semantic", "diff": "0 pp", "p": None, "tokens_per_success": "171 vs 171", "calls_per_success": "1.0 vs 1.0", "limitation": "8 easy JSON tasks; no constrained-specific gain; structural validity was already saturated"},
    {"rank": 7, "mechanism": "completion_contract", "label": "NO MEASURABLE BENEFIT", "success": "8/28 vs 8/28", "diff": "0 pp", "p": 1.0, "tokens_per_success": "17,697 vs 13,821", "calls_per_success": "11.88 vs 10.5", "limitation": "9 triggers; no recovery; extra cost"},
    {"rank": 8, "mechanism": "typed_json_tool", "label": "NO MEASURABLE BENEFIT", "success": "8/24 vs 7/24", "diff": "+4.2 pp", "p": 1.0, "tokens_per_success": "15,392 vs 13,846", "calls_per_success": "9.38 vs 9.57", "limitation": "7 wins/6 losses; extra catalog and calls"},
    {"rank": 9, "mechanism": "failure_conditioned_masi", "label": "NO MEASURABLE BENEFIT", "success": "8/28 vs 8/28", "diff": "0 pp", "p": 1.0, "tokens_per_success": "13,821 vs 13,821", "calls_per_success": "10.5 vs 10.5", "limitation": "fresh partition has no historical escape signature"},
]
write_json("discovery_rankings.json", {"rankings": rank, "note": "All labels are screening-only; no Stage C replication and the sealed holdout remains closed."})
write_json("pareto_frontier.json", {"points": [
    {"mechanism": "json_reminder", "success_rate": 11 / 24, "tokens_per_success": 9076.5, "calls_per_success": 6.36},
    {"mechanism": "python_literal_json", "success_rate": 8 / 24, "tokens_per_success": 12118.9, "calls_per_success": 8.38},
    {"mechanism": "lexical_prune_k8_restore", "success_rate": 1.0, "tokens_per_success": 14981.25, "calls_per_success": 3.0},
    {"mechanism": "oracle_subset", "success_rate": 1.0, "tokens_per_success": 1633.75, "calls_per_success": 3.0},
    {"mechanism": "direct", "success_rate": 8 / 28, "tokens_per_success": 13821.4, "calls_per_success": 10.5},
], "note": "Oracle is diagnostic only; lc is 4 tasks."})

# Resource and runtime.
runtime = {
    "gpu": "NVIDIA RTX 2000 Ada Generation", "vram_mib": 16380, "driver": "595.112.07", "cuda": "13.2",
    "vllm": "0.10.2", "model": "Qwen2.5-7B-Instruct-AWQ", "served_model": "qwen2.5-7b-instruct-awq",
    "quantization": "AWQ 4-bit", "tool_parser": "hermes", "context_limit": 16384,
    "prefix_caching": True, "chat_template_sha256": "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f",
    "model_revision_pinned": False, "gpu_start_utc": "2026-12-03T08:51:00Z", "gpu_stop_utc": "2026-12-03T09:49:49Z",
    "observed_minutes": 58.8, "vram_after_stop_mib": 2, "termination_confirmed": False,
}
write_json("runtime_identity.json", runtime)
write_json("gpu_resource_accounting.json", {"gpu_provider": "RunPod", "gpu": runtime["gpu"], "observed_minutes": 58.8,
                                             "gpu_cost_inr": None, "aicredits_inr": 0, "composio_inr": 0,
                                             "gpu_start_utc": runtime["gpu_start_utc"], "gpu_stop_utc": runtime["gpu_stop_utc"],
                                             "termination_confirmed": False, "note": "Services stopped; pod still present; user must terminate."})

# Copy frozen/authorization artifacts without secrets.
shutil.copy(ROOT / "reports/intelligence-lab/evidence/development_partition.json", EV / "frozen_development_manifest.json")
shutil.copy(ROOT / "reports/intelligence-lab/evidence/task_manifest.json", EV / "task_manifest.json")
shutil.copy(ROOT / "reports/intelligence-lab/evidence/sealed_holdout_commitment.json", EV / "sealed_holdout_commitment.json")
shutil.copy(ROOT / "reports/intelligence-lab-live-round1-auth.json", EV / "authorization_manifest.json")
shutil.copy(ROOT / "reports/intelligence-lab-live-round1-plan.json", EV / "experiment_plan.json")
write_json("experiment_registry.json", {"conditions": [c["label"] for c in json.loads((ROOT / "reports/intelligence-lab-live-round1-plan.json").read_text())["conditions"]],
                                            "note": "The corrected gateway rerun used A/B/C/E; D conditions were run in the main screening run."})

write_json("final_verdict.json", {
    "new_intelligence_beyond_masi": "One promising screening signal (json_reminder +16.7 pp, p=0.219) and a 4-task large-catalog pruning signal; neither replicated.",
    "constrained_generation": "NO MEASURABLE BENEFIT on 8 easy JSON tasks; 6/8 semantic in both ordinary and guided_json.",
    "normalization": "1 additional verified success, 0 regressions; 4 literal rewrites; token/success 12,119 vs 13,846.",
    "tool_catalog": "lexical prune 4/4 vs 2/4 and oracle 4/4 vs 2/4 on 4 lc tasks; compact 3/4 but no token/success gain. Screening only.",
    "completion": "9 activations, no additional success, +31,006 tokens and +11 calls: economics negative in this round.",
    "masi": "No fresh-partition benefit (8/28 all arms); historical causal result remains separately established.",
    "gateway": "A/B/C/E parity 8/28 after correcting an adapter-auth configuration failure; no duplicate transport in the reproducer.",
    "strongest_claim": "No new production-ready intelligence mechanism. JSON reminder and catalog pruning deserve Stage C replication.",
    "holdout": "SEALED and unopened.",
    "championship": "DO NOT INITIATE",
})
print("built", len(valid), "valid rows", len(traj), "trajectories")
