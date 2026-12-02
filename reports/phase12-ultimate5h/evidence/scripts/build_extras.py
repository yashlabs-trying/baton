import json
from pathlib import Path

ev = Path("reports/phase12-ultimate5h/evidence")


def write(name, obj):
    (ev / name).write_text(json.dumps(obj, indent=2), encoding="utf-8")


def lines(name, rows):
    (ev / name).write_text("\n".join(json.dumps(r, sort_keys=True) for r in rows) + "\n", encoding="utf-8")


lines("gpu_metrics.jsonl", [{"status": "BLOCKED", "reason": "GPU SSH refused"}])
lines("concurrency_results.jsonl", [{"status": "NOT_RUN", "note": "race/local tests only; no 500-concurrency campaign"}])
lines("memory_soak_samples.jsonl", [{"status": "NOT_RUN", "note": "no sustained soak"}])
lines("streaming_results.jsonl", [{"status": "LOCAL_PASS", "note": "Phase 11.5 streaming/tool tests; live GPU not run"}])
lines("fault_injection_results.jsonl", [{"status": "PARTIAL", "note": "local retry/cancellation tests pass; no broad fault campaign"}])
write("security_results.json", {"local": "tenant/session/sandbox tests pass", "live_composio": "no connected accounts", "cache_salt_engine": "NOT TESTED", "gpu": "BLOCKED"})
write("optimization_register.json", {"top20": [
    {"rank": 1, "problem": "GPU runtime unavailable for live cache/routing qualification", "source": "environment", "complexity": "external", "next": "re-provision GPU and run host smoke"},
    {"rank": 2, "problem": "fresh agent sample only +1/16 and floor-limited", "source": "benchmark design", "complexity": "medium", "next": "calibrated fresh partitions"},
    {"rank": 3, "problem": "no LiteLLM/Bifrost live comparator", "source": "competitive harness", "complexity": "medium", "next": "install pinned LiteLLM and matched arms"},
    {"rank": 4, "problem": "single-pass JSON decoding not implemented", "source": "internal/protocol", "complexity": "high", "next": "profile and prototype strict single-pass"},
    {"rank": 5, "problem": "incremental history/context processing", "source": "gateway", "complexity": "high", "next": "reuse immutable message metadata"},
    {"rank": 6, "problem": "cache residency inferred; silent restart stale", "source": "backend/pool", "complexity": "medium", "next": "deployment epoch/cached-token collapse"},
    {"rank": 7, "problem": "replica index stale after reorder/restart", "source": "affinity/table", "complexity": "medium", "next": "stable replica IDs"},
    {"rank": 8, "problem": "large ShapeOf cost after deterministic fix", "source": "affinity/fingerprint", "complexity": "medium", "next": "faster stable hash"},
    {"rank": 9, "problem": "general/escape partitions zero-success", "source": "task corpus", "complexity": "medium", "next": "calibrate difficulty/positive controls"},
    {"rank": 10, "problem": "no full memory soak/overload campaign", "source": "benchmark", "complexity": "medium", "next": "run soak and 500-concurrency"},
    {"rank": 11, "problem": "cache-salt engine enforcement unverified", "source": "vLLM runtime", "complexity": "medium", "next": "live two-tenant probe"},
    {"rank": 12, "problem": "provider protocol breadth untested", "source": "hosted", "complexity": "medium", "next": "Responses/Anthropic/Gemini matched tests"},
    {"rank": 13, "problem": "Composio external workflows blocked", "source": "accounts", "complexity": "external", "next": "connect disposable read-only account"},
    {"rank": 14, "problem": "reasoning/cache token accounting gaps", "source": "usage", "complexity": "low", "next": "normalize provider usage"},
    {"rank": 15, "problem": "regeneration+MASI interaction unverified", "source": "gateway", "complexity": "medium", "next": "isolated ablation"},
    {"rank": 16, "problem": "gateway cancellation GPU evidence absent", "source": "runtime", "complexity": "medium", "next": "live cancellation probe"},
    {"rank": 17, "problem": "provider prompt-cache hints unsupported", "source": "compat", "complexity": "medium", "next": "evaluate OpenAI/Anthropic fields"},
    {"rank": 18, "problem": "large-body CPU/memory latency", "source": "gateway", "complexity": "high", "next": "profile 8MiB"},
    {"rank": 19, "problem": "cache simulation assumptions optimistic", "source": "tools/phase11/routesim", "complexity": "medium", "next": "sensitivity sweep/live calibration"},
    {"rank": 20, "problem": "no championship-grade sample sizes", "source": "stats", "complexity": "high", "next": "sealed larger campaign"},
]})
print("extra evidence written")
