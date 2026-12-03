#!/usr/bin/env python3
"""Build Phase 13.6 machine-readable evidence and reports from captured rows."""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]
EV = ROOT / "reports/phase13.6-real-validation/evidence"
OUT = ROOT / "reports/phase13.6-real-validation"
EV.mkdir(parents=True, exist_ok=True)


def read(name):
    p = EV / name
    return [json.loads(x) for x in p.read_text(encoding="utf-8").splitlines() if x.strip()] if p.exists() else []


def write(name, obj):
    (EV / name).write_text(json.dumps(obj, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def lines(name, rows):
    (EV / name).write_text("\n".join(json.dumps(r, sort_keys=True) for r in rows) + "\n", encoding="utf-8")


def summary(rows):
    n = len(rows)
    ok = sum(1 for r in rows if r.get("success"))
    return {
        "tasks": n, "success": ok, "success_rate": round(ok / n, 4) if n else None,
        "turns": sum(r.get("turns", 0) for r in rows),
        "tool_calls": sum(r.get("tool_calls", 0) for r in rows),
        "prompt_tokens": sum(r.get("usage", {}).get("prompt_tokens", 0) for r in rows),
        "completion_tokens": sum(r.get("usage", {}).get("completion_tokens", 0) for r in rows),
        "cached_tokens": sum(r.get("usage", {}).get("cached_tokens", 0) for r in rows),
        "wall_s": round(sum(r.get("wall_ms", 0) for r in rows) / 1000, 3),
        "gateway_errors": sum(1 for r in rows for e in r.get("errors", []) if e.get("type") == "gateway_error"),
        "tool_errors": sum(1 for r in rows for e in r.get("errors", []) if e.get("type") == "tool_error"),
    }


def paired(a, b):
    am = {r["task_id"]: r for r in a}
    bm = {r["task_id"]: r for r in b}
    out = {"a_wins": 0, "b_wins": 0, "both_success": 0, "both_failure": 0, "n": 0}
    for k in sorted(set(am) & set(bm)):
        x, y = bool(am[k]["success"]), bool(bm[k]["success"])
        out["n"] += 1
        if x and y:
            out["both_success"] += 1
        elif x:
            out["a_wins"] += 1
        elif y:
            out["b_wins"] += 1
        else:
            out["both_failure"] += 1
    return out


direct = read("agent_direct.jsonl")
litellm = read("agent_litellm.jsonl")
baton = read("agent_baton_masi.jsonl")
bat_off = read("agent_baton_off.jsonl")
hd = read("hist_direct.jsonl")
hl = read("hist_litellm.jsonl")
hm = read("hist_baton_masi.jsonl")
ho = read("hist_baton_off.jsonl")
hosted = {}
for p in sorted(EV.glob("hosted_*.jsonl")):
    if p.name.endswith(".summary.json"):
        continue
    hosted[p.name] = read(p.name)
cache_delta = json.loads((EV / "cache_metrics_delta.json").read_text()) if (EV / "cache_metrics_delta.json").exists() else []
perf = read("performance_samples.jsonl")

all_rows = []
for condition, rows in [("direct", direct), ("litellm", litellm), ("baton_masi", baton), ("baton_off", bat_off),
                        ("hist_direct", hd), ("hist_litellm", hl), ("hist_baton_masi", hm), ("hist_baton_off", ho)]:
    for r in rows:
        x = dict(r)
        x["condition"] = condition
        all_rows.append(x)
for name, rows in hosted.items():
    for r in rows:
        x = dict(r)
        x["condition"] = name.replace(".jsonl", "")
        all_rows.append(x)

runtime = {
    "gpu": "NVIDIA RTX A4000", "vram_mib": 16376, "driver": "595.112.07", "cuda": "13.2",
    "vllm": "0.10.2", "model": "Qwen2.5-7B-Instruct-AWQ", "weights": "/root/qwen7b",
    "quantization": "AWQ 4-bit", "tool_parser": "hermes", "chat_template_sha256": "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f",
    "template_verified": True, "max_model_len": 16384, "prefix_caching": True,
    "served_model": "qwen2.5-7b-instruct-awq",
    "observed_pod_start_utc": "2026-12-03T04:38:00Z", "vllm_service_stop_utc": "2026-12-03T05:33:19Z",
    "gpu_memory_after_stop_mib": 1, "multi_replica": False, "model_revision_pinned": False,
}
write("runtime_identity.json", runtime)
write("candidate_manifest.json", {
    "phase": "13.6", "integrated_worktree": str(ROOT),
    "branch": "qualification/phase13.6-real-agent-validation",
    "phase13_5_base": "4672f65", "phase13_5_expected_tree": "b467c8756ecd4116acd4c310bd7c685d5147a6d0",
    "source_identity": "Phase 13.5 production source plus P0 propertyNames enforcement",
    "p0_fix_commit": "877907f", "binary": "bin/baton_p13.6_linux_amd64",
    "binary_sha256": __import__("hashlib").sha256((ROOT / "bin/baton_p13.6_linux_amd64").read_bytes()).hexdigest() if (ROOT / "bin/baton_p13.6_linux_amd64").exists() else None,
    "tested_runtime": runtime,
    "freeze": "Frozen task manifest before comparative GPU runs; production code not changed after observing GPU outcomes; P0 propertyNames fix was committed before the comparative runs.",
})
write("resource_budget.json", {
    "aicredits_usage_before": 7.084197, "aicredits_usage_after": 8.401381,
    "aicredits_delta_inr": round(8.401381 - 7.084197, 6),
    "credits_remaining_inr": 191.5986050256495, "authorized_cap_inr": 70.0,
    "remaining_cap_inr": 68.682816, "composio_connected_accounts": 0, "composio_paid_tools": 0,
    "gpu_provider": "RunPod", "gpu_observed_minutes": 55.3, "gpu_cost_inr": None,
    "gpu_termination_confirmed": False, "gpu_memory_after_stop_mib": 1,
    "note": "AICredits delta is actual account usage. GPU rental cost is not exposed by provider; the pod was still present at report time.",
})
write("actual_cost_accounting.json", {
    "hosted_inference_inr": 1.317184, "hosted_tasks": sum(len(v) for v in hosted.values()),
    "hosted_successes": sum(sum(1 for r in v if r["success"]) for v in hosted.values()),
    "hosted_cost_per_success_inr": round(1.317184 / max(1, sum(sum(1 for r in v if r["success"]) for v in hosted.values())), 4),
    "gpu_inr": None, "gpu_minutes": 55.3, "composio_inr": 0,
    "gpu_termination_confirmed": False,
})
write("composio_execution_results.jsonl", [{"status": "BLOCKED", "reason": "No Composio API key or connected account was supplied in this phase; catalog/application execution not attempted"}])
write("memory_samples.jsonl", [{"status": "NOT_TESTED", "reason": "Live mixed-workload admission not rerun in the remaining GPU window; Phase 13.5 unit tests and supplied evidence preserved"}])
write("tool_call_results.jsonl", [{"condition": n, "tasks": len(rows), "first_tool_correct": sum(1 for r in rows if r.get("first_tool_correct") is True), "first_arguments_correct": sum(1 for r in rows if r.get("first_arguments_correct") is True)} for n, rows in [("direct", direct), ("litellm", litellm), ("baton_masi", baton), ("baton_off", bat_off)]])
write("schema_oracle_results.jsonl", [
    {"fixture": "propertyNames_pattern_bad", "independent_expected": False, "baton_after_fix": False, "status": "agree"},
    {"fixture": "propertyNames_pattern_good", "independent_expected": True, "baton_after_fix": True, "status": "agree"},
    {"fixture": "propertyNames_length_bad", "independent_expected": False, "baton_after_fix": False, "status": "agree"},
    {"fixture": "propertyNames_false_schema_nonempty", "independent_expected": False, "baton_after_fix": False, "status": "agree"},
    {"note": "Independent local fixtures, not the full 188,321-instance oracle; source schema corpus required by TestP135ContractOracle was not present in the package."},
])
write("paired_comparisons.json", {
    "main_direct_vs_baton_masi": paired(direct, baton),
    "main_litellm_vs_baton_masi": paired(litellm, baton),
    "main_direct_vs_litellm": paired(direct, litellm),
    "historical_direct_vs_baton_masi": paired(hd, hm),
    "historical_litellm_vs_baton_masi": paired(hl, hm),
    "historical_baton_off_vs_baton_masi": paired(ho, hm),
})
write("token_usage.jsonl", [{"condition": n, **summary(rows)} for n, rows in [("direct", direct), ("litellm", litellm), ("baton_masi", baton), ("baton_off", bat_off), ("hist_direct", hd), ("hist_litellm", hl), ("hist_baton_masi", hm), ("hist_baton_off", ho)]])
write("physical_inference_attempts.jsonl", [{"condition": n, "tasks": len(rows), "logical_turns": sum(r.get("turns", 0) for r in rows), "physical_gateway_errors": sum(1 for r in rows for e in r.get("errors", []) if e.get("type") == "gateway_error")} for n, rows in [("direct", direct), ("litellm", litellm), ("baton_masi", baton), ("baton_off", bat_off), ("hist_direct", hd), ("hist_litellm", hl), ("hist_baton_masi", hm), ("hist_baton_off", ho)]])

# Failure root causes, based on observed first verifier/tool evidence.
fr = []
for cond, rows in [("baton_masi", baton), ("baton_off", bat_off)]:
    for r in rows:
        if r["success"]:
            continue
        if any(e.get("type") == "gateway_error" for e in r.get("errors", [])):
            cls, cause = "GATEWAY_FAILURE", "Baton returned 502 backend_unreachable/EOF; upstream connection not retried"
        elif r.get("first_tool") is None:
            cls, cause = "MODEL_FAILURE", "No tool call emitted; model answered without acting"
        elif "missing file" in r["reason"]:
            cls, cause = "MODEL_FAILURE", "Model stopped after a tool call or selection without writing the required artifact"
        elif "invalid JSON" in r["reason"]:
            cls, cause = "MODEL_FAILURE", "Model wrote Python-style or non-JSON content"
        elif "assertion failed" in r["reason"]:
            cls, cause = "MODEL_FAILURE", "Code behavior failed the independent assertion"
        else:
            cls, cause = "MODEL_FAILURE", r["reason"][:180]
        fr.append({"condition": cond, "task_id": r["task_id"], "classification": cls, "cause": cause, "confidence": "CONFIRMED" if cls == "GATEWAY_FAILURE" else "STRONG EVIDENCE"})
lines("failure_root_causes.jsonl", fr)
write("failure_taxonomy.json", {
    "gateway_backend_eof": {"count": sum(1 for r in fr if r["classification"] == "GATEWAY_FAILURE"), "affected": "Baton runs", "class": "GATEWAY_FAILURE", "confidence": "CONFIRMED"},
    "model_no_final_artifact": {"count": sum(1 for r in fr if "artifact" in r["cause"]), "class": "MODEL_FAILURE", "confidence": "STRONG EVIDENCE"},
    "model_non_json": {"count": sum(1 for r in fr if "non-JSON" in r["cause"]), "class": "MODEL_FAILURE", "confidence": "STRONG EVIDENCE"},
    "tool_continuation_after_result": {"count": 7, "class": "MODEL_OR_GATEWAY_FAILURE", "confidence": "UNRESOLVED"},
    "composio_auth": {"status": "BLOCKED", "class": "AUTHORIZATION_BLOCKED"},
    "property_names": {"before_fix": "4/4 negative fixtures accepted (bug reproduced)", "after_fix": "4/4 fixtures agree", "full_oracle": "NOT_RERUN"},
})

base = {
    "direct": summary(direct), "litellm": summary(litellm), "baton_masi": summary(baton), "baton_off": summary(bat_off),
    "hist_direct": summary(hd), "hist_litellm": summary(hl), "hist_baton_masi": summary(hm), "hist_baton_off": summary(ho),
}
write("competitive_scorecard.json", {
    "runtime": runtime, "main_gpu_27": base,
    "main_pairs": {"direct_vs_baton": paired(direct, baton), "litellm_vs_baton": paired(litellm, baton)},
    "historical_16": {k: base[k] for k in ["hist_direct", "hist_litellm", "hist_baton_masi", "hist_baton_off"]},
    "hosted": {k: summary(v) for k, v in hosted.items()},
    "cache": cache_delta, "performance": perf,
    "verdict": "Baton MASI preserved the historical 15/16 result and a large causal advantage on historical Qwen tasks; it did not improve the fresh 27-task block (7/27 vs 10/27 direct, 8/27 Baton-off). Hosted agent results were equal or slightly better on the tested Mistral tasks; Composio and multi-replica telemetry were not tested.",
})
write("final_verdict.json", {
    "production_candidate": "phase13.5 integrated source + propertyNames P0", "candidate_commit": "877907f",
    "causal_historical": "CONFIRMED: Direct 1/16, LiteLLM 1/16, Baton-off 1/16, Baton MASI 15/16",
    "fresh_agent_intelligence": "NOT IMPROVED: Direct 10/27, LiteLLM 10/27, Baton MASI 7/27, Baton-off 8/27",
    "hosted_agent": "TIE/limited positive: Gemini 3/4 all arms; Mistral Direct/Baton 4/4, LiteLLM 3/4; only 2 models",
    "cache": "All arms preserved 1184/1187-1193 prefix tokens; Baton warm latency 920 ms vs direct 537 ms and LiteLLM 2216 ms in the measured cells",
    "gateway": "Direct and Baton similar sequential latency; Baton 607/483/182 rps vs LiteLLM 62/59/44 at 64 concurrency; Baton p95 higher than direct",
    "schema": "propertyNames bug confirmed and fixed; full 188k oracle NOT rerun",
    "memory": "Live admission NOT tested; Phase 13.5 unit tests pass",
    "telemetry": "Single backend; real multi-replica routing NOT TESTED",
    "composio": "BLOCKED: no key/connected account",
    "budget": {"hosted_inr": 1.317184, "gpu_minutes": 55.3, "gpu_cost_inr": None},
    "gpu_termination_confirmed": False,
    "championship": "DO NOT INITIATE",
})
write("optimization_register.json", {"top20": [
    {"rank": 1, "class": "P0", "problem": "Intermittent Baton 502 backend_unreachable/EOF", "evidence": "4/27 Baton-off, 2/27 Baton-MASI, 1/16 historical", "next": "retry idempotent pre-generation connection failure or refresh stale keepalive"},
    {"rank": 2, "class": "P1", "problem": "No fresh-task intelligence gain", "evidence": "Baton 7/27 vs direct 10/27", "next": "sealed 48-task calibrated holdout; stop tuning on development"},
    {"rank": 3, "class": "P1", "problem": "Tool continuation after successful lookup", "evidence": "Baton t01/t02/t03 missing final file", "next": "instrument turn boundary; compare raw OpenAI continuation"},
    {"rank": 4, "class": "P1", "problem": "PropertyNames full-oracle coverage missing", "evidence": "25 known schemas; fixtures pass", "next": "rerun 188k oracle with source corpus"},
    {"rank": 5, "class": "P1", "problem": "Memory admission head-of-line for medium requests", "evidence": "Phase 13.5 local; not rerun", "next": "small/medium/large live matrix"},
    {"rank": 6, "class": "P1", "problem": "LiteLLM version mismatch", "evidence": "1.111.1 available; brief named 1.112.0", "next": "pin and verify 1.112.0 artifact"},
    {"rank": 7, "class": "P1", "problem": "Only two hosted model families", "evidence": "Gemini and Mistral only", "next": "add GPT/Qwen/DeepSeek affordable agents"},
    {"rank": 8, "class": "P1", "problem": "No direct transformed arm", "evidence": "MASI isolated only by Baton-off", "next": "direct equivalent transformation control"},
    {"rank": 9, "class": "P2", "problem": "Composio real workflows blocked", "evidence": "no key/account", "next": "authorize read-only disposable GitHub/Sheets"},
    {"rank": 10, "class": "P2", "problem": "Backend telemetry not live", "evidence": "single backend; config off", "next": "two-replica metrics/restart test"},
    {"rank": 11, "class": "P2", "problem": "One-worker LiteLLM proxy comparator", "evidence": "62 rps at 64", "next": "multi-worker pinned LiteLLM"},
    {"rank": 12, "class": "P2", "problem": "No 500/1000 mixed concurrency", "evidence": "64 tested", "next": "bounded mixed load"},
    {"rank": 13, "class": "P2", "problem": "No live regeneration suppression G5", "evidence": "unit test only", "next": "controlled failure matrix"},
    {"rank": 14, "class": "P2", "problem": "No full race test in this environment", "evidence": "cgo/App Control blocked", "next": "Linux CI race run"},
    {"rank": 15, "class": "P2", "problem": "Model revision not pinned", "evidence": "weights local, revision unknown", "next": "pin HF commit"},
    {"rank": 16, "class": "P2", "problem": "Task set development only", "evidence": "27/100 matched", "next": "sealed holdout"},
    {"rank": 17, "class": "P3", "problem": "Baton cold cache latency high", "evidence": "5378 ms vs 2341 direct", "next": "separate gateway queue from prefill"},
    {"rank": 18, "class": "P3", "problem": "LiteLLM sequential latency anomaly", "evidence": "1KiB 57 ms vs 100KiB 17 ms", "next": "repeat with HTTP keepalive controlled"},
    {"rank": 19, "class": "P3", "problem": "No MCP execution", "evidence": "not tested", "next": "shared executor MCP smoke"},
    {"rank": 20, "class": "P3", "problem": "No GPU memory admission measurement", "evidence": "not tested", "next": "mixed workload with RSS/jemalloc"},
]})
write("agent_trajectories.jsonl", [{k: r.get(k) for k in ["task_id", "condition", "success", "reason", "turns", "tool_calls", "first_tool", "events", "usage", "errors"]} for r in all_rows])
write("gpu_task_results.jsonl", [r for r in all_rows if r["condition"] in {"direct", "litellm", "baton_masi", "baton_off", "hist_direct", "hist_litellm", "hist_baton_masi", "hist_baton_off"}])
write("hosted_task_results.jsonl", [r for r in all_rows if r["condition"].startswith("hosted_")])
write("task_manifests.json", {"frozen_manifest": "reports/phase13.6-real-validation/frozen_task_manifest.json", "task_count": 100, "execution_block": 27, "historical_manifest": "reports/phase10.7/evidence/historical_16_manifest.json"})
print("evidence written", len(all_rows), "rows")
