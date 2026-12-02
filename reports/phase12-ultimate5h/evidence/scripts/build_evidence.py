import json
import hashlib
from pathlib import Path

root = Path(".")
ev = Path("reports/phase12-ultimate5h/evidence")
ev.mkdir(parents=True, exist_ok=True)


def sha(p):
    return hashlib.sha256(Path(p).read_bytes()).hexdigest()


def write(name, obj):
    (ev / name).write_text(json.dumps(obj, indent=2), encoding="utf-8")


def lines(name, rows):
    (ev / name).write_text("\n".join(json.dumps(r, sort_keys=True) for r in rows) + "\n", encoding="utf-8")


write("candidate_manifest.json", {
    "tag": "e61a34b", "production_code": "ac9281b",
    "source_tree": "a2c0af4f8a4e1943cac1f81fa67437f9c7959311",
    "worktree": "C:/Users/yashs/baton-qual7-ultimate5h",
    "binary": "bin/baton_p11.5_linux_amd64",
    "binary_sha256": sha("bin/baton_p11.5_linux_amd64"),
    "source_identity": "Phase 11.5 frozen candidate",
})
write("environment_manifest.json", {
    "local": "Windows host + WSL Ubuntu", "go": "go1.24.7 linux/amd64",
    "gpu_access": "BLOCKED: SSH endpoint 213.173.110.196:17618 refused at 2026-12-02T17:07Z",
    "hosted": "AICredits api.aicredits.in", "composio": "backend.composio.dev v3",
    "secrets": "provided via ignored temp env file; not printed",
})
write("resource_budget.json", {
    "aicredits_usage_after": 5.823665, "aicredits_credits_inr": 194.17631969125802,
    "authorized_cap_inr": 70.0, "remaining_cap_inr": 64.176335,
    "hosted_recorded_cost_inr": 0.101523, "composio_connected_accounts": 0,
    "gpu_rented": False,
})
write("runtime_identity.json", {
    "status": "BLOCKED", "reason": "GPU SSH connection refused; no serving instance contacted",
    "expected": {"model": "Qwen2.5-7B-Instruct-AWQ", "backend": "vLLM 0.10.2", "parser": "hermes",
                 "template_sha256": "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f"},
    "actual": "none",
})
write("frozen_hypotheses.json", {
    "frozen_before_results": True,
    "H1": "Baton lower gateway overhead than LiteLLM: NOT TESTED",
    "H2": "Baton lower memory: NOT TESTED",
    "H3": "correctness under high concurrency: LOCAL RACE ONLY",
    "H4": "retry amplification elimination: LOCAL PASS (6->3 unit scenario)",
    "H5": "production MASI benefit: REPLAY PASS 16/16; live GPU BLOCKED",
    "H6": "fresh MASI improvement: NOT TESTED",
    "H7": "cache routing improves prefix reuse: SIMULATION ONLY",
    "H8": "cache routing latency/overload: SIMULATION ONLY",
    "H9": "tool integrity across models: HOSTED 15/15 pairs exact match",
    "H10": "verified agent outcomes/cost: NOT TESTED live",
    "H11": "context estimates: PRIOR REPLAY 8.50% anchored / 2.75% calibrated n=29",
    "H12": "tenant/original contract: LOCAL PASS; live engine enforcement not tested",
})
write("model_capability_matrix.json", {
    "catalog_models": 546, "tested_models": 5,
    "models": ["google/gemini-3.1-flash-lite", "mistralai/ministral-3b-2512",
               "qwen/qwen3.5-9b", "deepseek/deepseek-v4-flash", "openai/gpt-5.4-nano"],
    "hosted_tool_pairs": 15, "http_200": 30, "exact_tool_call_match": 15,
})
write("provider_protocol_results.json", {
    "tested": ["AICredits OpenAI Chat Completions"],
    "not_tested": ["OpenAI Responses live", "Anthropic Messages live", "Gemini GenerateContent live", "live streaming"],
    "hosted_calls": 30, "classification": "REAL HOSTED INFERENCE MEASUREMENT",
})
write("schema_validation_results.json", {
    "source": "Composio v3 tools catalog, first 1000", "compile_ok": 1000,
    "compile_no_unenforced_keyword": 847, "masi_applied": 221,
    "gemini_rejected": 317, "root_additionalProperties_false": 223,
    "unsupported_keywords": {"nullable": 142, "propertyNames": 11},
})
write("composio_task_results.json", {
    "catalog_total_tools": 82261, "sample_tools": 1000, "connected_accounts": 0,
    "schema_sample": "0CODEKIT_CALCULATE_BMI",
    "real_external_execution": "BLOCKED: no connected accounts", "mcp": "NOT TESTED",
})
lines("gpu_task_results.jsonl", [{"status": "BLOCKED", "reason": "GPU SSH endpoint refused; no inference executed"}])
lines("physical_inference_attempts.jsonl", [{"status": "PARTIAL", "hosted_calls": 30, "gpu_calls": 0}])
lines("upstream_request_evidence.jsonl", [{"status": "NOT_CAPTURED", "reason": "hosted bodies not retained"}])
lines("upstream_response_evidence.jsonl", [{"status": "PARTIAL", "source": "hosted_tool_results.jsonl"}])
write("cache_routing_results.json", {"status": "SIMULATION ONLY", "source": "cache_observations.jsonl", "gpu": "NOT TESTED"})
write("pair_comparison_results.json", {"hosted_pairs": 15, "exact_tool_calls": 15, "agent_tasks": "NOT TESTED", "gpu": "BLOCKED"})
write("resource_accounting.json", {"gpu_inr": 0, "gpu_minutes": 0, "hosted_inr": 0.101523, "composio_inr": 0, "paid_tools": 0})
write("failure_taxonomy.json", {
    "GPU_ACCESS_BLOCKED": "SSH refused; no GPU experiment",
    "COMPOSIO_AUTH_BLOCKED": "0 connected accounts; no external workflows",
    "LITELLM_NOT_TESTED": "no verified pinned competitor installed",
    "HOSTED_TOOL_FAILURES": 0,
    "COMPOSIO_SCHEMA_REJECTIONS": 317,
})
write("competitive_scorecard.json", {
    "gateway_speed": "NOT TESTED in Phase 12 (prior local data only)",
    "memory": "NOT TESTED vs LiteLLM", "throughput": "NOT TESTED",
    "cache": "SIMULATION ONLY", "prefill": "NOT TESTED",
    "agent_intelligence": "NOT TESTED live", "universal_tool_calling": "15/15 hosted pairs exact match",
    "schema_validation": "local corpus only", "provider_compatibility": "AICredits OpenAI Chat only",
    "real_composio": "BLOCKED", "live_inference": "BLOCKED", "baton_vs_litellm": "INCONCLUSIVE",
})
write("final_verdict.json", {
    "campaign": "PARTIAL: GPU blocked; hosted/local/Composio schema executed",
    "causal": "PRIOR REPLAY ONLY; no new GPU", "intelligence": "NOT TESTED live",
    "efficiency": "NOT TESTED live", "safety": "PASS WITH CONDITIONS locally; live blocked",
    "competitive": "INCONCLUSIVE", "championship_readiness": "BLOCKED",
    "gpu_cost_inr": 0, "hosted_cost_inr": 0.101523,
    "termination": "N/A: no GPU instance connected",
})
print("evidence written")
