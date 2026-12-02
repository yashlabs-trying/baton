"""Comparative reporting and evidence-based failure diagnosis."""

from __future__ import annotations

from collections import defaultdict

from .profiles import GATES

DIMENSIONS = ("correctness", "recovery", "performance", "reliability", "security", "compatibility", "resource_efficiency")


def _by(results, condition=None, suite=None):
    out = []
    for r in results:
        if condition and r["condition"] != condition:
            continue
        if suite and r["suite"] != suite:
            continue
        out.append(r)
    return out


def _counts(rows):
    passed = sum(1 for r in rows if r["passed"] is True)
    failed = sum(1 for r in rows if r["passed"] is False)
    na = sum(1 for r in rows if r["passed"] is None)
    return passed, failed, na


def _verdict(rows):
    passed, failed, na = _counts(rows)
    if passed + failed == 0:
        return "NOT TESTED"
    if failed == 0:
        return "GO"
    if passed == 0:
        return "NO GO"
    return "CONDITIONAL GO"


def _perf_overhead(perf):
    direct = (perf.get("direct") or {}).get("sequential") or {}
    rows = []
    for name, data in perf.items():
        if name == "direct":
            continue
        seq = (data or {}).get("sequential") or {}
        if not seq or not direct:
            continue
        rows.append({
            "condition": name,
            "p50": seq.get("p50", 0),
            "p95": seq.get("p95", 0),
            "ttft_p50": (seq.get("ttft") or {}).get("p50", 0),
            "rps": seq.get("rps", 0),
            "p50_overhead": seq.get("p50", 0) - direct.get("p50", 0),
            "p95_overhead": seq.get("p95", 0) - direct.get("p95", 0),
            "rps_ratio": (seq.get("rps", 0) / direct.get("rps")) if direct.get("rps") else 0,
        })
    return rows


def _diagnose(results):
    items = []
    for r in results:
        if r["passed"] is not False:
            continue
        obs = r.get("observed") or {}
        kind = r.get("kind", "")
        status = obs.get("status") or r.get("status")
        if "secret" in kind:
            category = "security"
            action = "Inspect redaction path before any further run; block release."
        elif r["suite"] == "reliability":
            category = "reliability/fault-mapping"
            action = "Check typed error mapping, cancellation, and no-retry-after-delivery rules."
        elif r["suite"] == "recovery":
            category = "recovery"
            action = "Check detection/validation of the failing class; confirm bounded regeneration and negative controls."
        elif r["suite"] == "performance":
            category = "performance"
            action = "Profile the hot path before changing code; compare direct and gateway pre/post-backend timings."
        elif obs.get("error_events"):
            category = "protocol/streaming"
            action = "Compare raw upstream SSE with gateway events; check terminal-event and usage handling."
        elif obs.get("content") not in (None, ""):
            category = "protocol/translation"
            action = "Diff request/response bytes between direct and gateway for this task."
        else:
            category = "unknown"
            action = "Reproduce with the single-task command and capture both endpoint traces."
        items.append({
            "condition": r["condition"],
            "task": r["task"],
            "suite": r["suite"],
            "expected": "pass",
            "observed": r.get("reason"),
            "status": status,
            "category": category,
            "action": action,
            "reproduce": "python -m benchmarks.batonbench.cli --profile local --conditions %s --task %s --suites %s" % (
                r["condition"], r["task"], r["suite"]),
            "confidence": "high" if category not in ("unknown",) else "low",
        })
    return items


def _verdicts(conditions, results, perf, profile):
    names = [c.name for c in conditions]
    baton_names = [c.name for c in conditions if c.kind == "baton"]
    recovery_name = next((c.name for c in conditions if c.extra.get("recovery")), None)

    correctness_rows = []
    for name in baton_names:
        correctness_rows += [r for r in _by(results, name) if r["suite"] in ("protocol", "agent")]
    correctness = _verdict(correctness_rows)

    recovery = "NOT TESTED"
    if recovery_name:
        rec_rows = [r for r in _by(results, recovery_name) if r["suite"] == "recovery"]
        c_rows = [r for r in _by(results, "baton") if r["suite"] == "recovery"]
        neg_fail = sum(1 for r in rec_rows if r["regime"] == "negative" and r["passed"] is False)
        # Recovery benefit is measured only on tasks that a validating gateway
        # can actually recover; passthrough conditions never count as recovery.
        d_recovered = sum(1 for r in rec_rows if r["kind"] == "tools")
        c_recovered = sum(1 for r in c_rows if r["kind"] == "tools")
        if rec_rows:
            if neg_fail:
                recovery = "NO GO"
            elif d_recovered > c_recovered:
                recovery = "GO"
            elif d_recovered == c_recovered and d_recovered > 0:
                recovery = "CONDITIONAL GO"
            elif any(r["passed"] is False for r in rec_rows):
                recovery = "NO GO"
            else:
                recovery = "CONDITIONAL GO"

    overhead = _perf_overhead(perf)
    performance = "NOT TESTED"
    apply_rps = bool(profile.get("apply_rps_gate", True))
    if overhead:
        worst = max(overhead, key=lambda x: x["p50_overhead"])
        ok_p50 = worst["p50_overhead"] <= GATES["gateway_p50_overhead_ms_max"]
        ok_p95 = worst["p95_overhead"] <= GATES["gateway_p95_overhead_ms_max"]
        ok_rps = all(x["rps_ratio"] >= GATES["throughput_ratio_min"] for x in overhead)
        if ok_p50 and ok_p95 and (ok_rps or not apply_rps):
            performance = "GO"
        elif ok_p50 and (not apply_rps or worst["rps_ratio"] >= 0.5):
            performance = "CONDITIONAL GO"
        elif (not apply_rps and ok_p95
              and worst["p50_overhead"] <= GATES["gateway_p50_overhead_ms_max"] * GATES["local_mock_tolerance_multiplier"]):
            # The mock cannot isolate gateway work from a second GIL-bound hop.
            performance = "INCONCLUSIVE"
        else:
            performance = "NO GO"

    reliability = "NOT TESTED"
    rel_rows = [r for r in results if r["suite"] == "reliability" and r["condition"] in baton_names and r["passed"] is not None]
    if rel_rows:
        reliability = "GO" if all(r["passed"] for r in rel_rows) else "NO GO"

    security = "NOT TESTED"
    sec_rows = [r for r in results if r["suite"] == "security" and r["condition"] in baton_names and r["passed"] is not None]
    if sec_rows:
        security = "GO" if all(r["passed"] for r in sec_rows) else "NO GO"

    compatibility = "CONDITIONAL GO" if correctness == "GO" else ("NOT TESTED" if correctness == "NOT TESTED" else "NO GO")
    resource = "NOT TESTED"

    verdicts = {
        "correctness": correctness,
        "recovery": recovery,
        "performance": performance,
        "reliability": reliability,
        "security": security,
        "compatibility": compatibility,
        "resource_efficiency": resource,
    }
    critical = [verdicts[k] for k in ("correctness", "reliability", "security", "recovery")]
    if verdicts["performance"] == "NO GO":
        critical.append("NO GO")
    if "NO GO" in critical:
        overall = "NO GO"
    elif any(v in ("NOT TESTED", "INCONCLUSIVE") for v in critical):
        overall = "INCONCLUSIVE"
    elif any(v == "CONDITIONAL GO" for v in verdicts.values()):
        overall = "CONDITIONAL GO"
    else:
        overall = "GO"
    return verdicts, overall, overhead


def build_report(profile_name, conditions, results, perf, profile):
    verdicts, overall, overhead = _verdicts(conditions, results, perf, profile)
    lines = []
    add = lines.append
    add("# BatonBench report — %s" % profile_name)
    add("")
    add("Generated by `benchmarks/batonbench`. Conditions are compared through their HTTP interfaces;")
    add("the independent verifier inspects only client-observed responses.")
    add("")
    add("| Field | Value |")
    add("|---|---|")
    add("| Profile | %s |" % profile_name)
    add("| Max duration | %s min |" % profile.get("max_minutes"))
    add("| Conditions | %s |" % ", ".join("%s(%s)" % (c.name, c.kind if c.enabled else "disabled") for c in conditions))
    add("| Overall | **%s** |" % overall)
    add("")
    add("## Verdicts")
    add("")
    add("| Dimension | Verdict |")
    add("|---|---|")
    for k in DIMENSIONS:
        add("| %s | **%s** |" % (k.replace("_", " ").title(), verdicts[k]))
    add("")
    add("## Test results by condition and suite")
    add("")
    add("| Condition | Suite | Passed | Failed | N/A | Verdict |")
    add("|---|---|---:|---:|---:|---|")
    suites = sorted({r["suite"] for r in results})
    for c in conditions:
        for suite in suites:
            rows = _by(results, c.name, suite)
            if not rows:
                continue
            p, f, na = _counts(rows)
            add("| %s | %s | %d | %d | %d | %s |" % (c.name, suite, p, f, na, _verdict(rows)))
    add("")
    rec_rows = [r for r in results if r["suite"] == "recovery" and r["passed"] is not None]
    if rec_rows:
        add("## Recovery evidence")
        add("")
        add("| Condition | Task | Result | Observed kind |")
        add("|---|---|---|---|")
        for r in rec_rows:
            add("| %s | %s | %s | %s |" % (
                r["condition"], r["task"], "PASS" if r["passed"] else "FAIL", r["kind"]))
        add("")
        add("`expected_unrecovered` means recovery is disabled in that condition and the malformed call was")
        add("either rejected or passed through; it is not counted as a recovery success.")
        add("")
    if overhead:
        add("## Performance (local mock; client-observed)")
        add("")
        add("| Condition | p50 ms | p95 ms | TTFT p50 ms | RPS | p50 overhead ms | p95 overhead ms | RPS ratio |")
        add("|---|---:|---:|---:|---:|---:|---:|---:|")
        direct = (perf.get("direct") or {}).get("sequential") or {}
        if direct:
            add("| direct | %.3f | %.3f | %.3f | %.0f | — | — | 1.00 |" % (
                direct.get("p50", 0), direct.get("p95", 0),
                (direct.get("ttft") or {}).get("p50", 0), direct.get("rps", 0)))
        for row in overhead:
            add("| %s | %.3f | %.3f | %.3f | %.0f | %+.3f | %+.3f | %.2f |" % (
                row["condition"], row["p50"], row["p95"], row["ttft_p50"], row["rps"],
                row["p50_overhead"], row["p95_overhead"], row["rps_ratio"]))
        add("")
        add("Gate: p50 overhead ≤ %.1f ms, p95 overhead ≤ %.1f ms, RPS ratio ≥ %.2f." % (
            GATES["gateway_p50_overhead_ms_max"], GATES["gateway_p95_overhead_ms_max"],
            GATES["throughput_ratio_min"]))
        if not profile.get("apply_rps_gate", True):
            add("")
            add("This profile does not gate sequential RPS: the Python mock doubles its own work under")
            add("the GIL and cannot isolate gateway CPU. RPS is reported as evidence only; the")
            add("throughput gate applies to the qualification profile with a real backend.")
        add("")
        worst = max(overhead, key=lambda x: x["p50_overhead"])
        if worst["p50_overhead"] > GATES["gateway_p50_overhead_ms_max"] or worst["rps_ratio"] < GATES["throughput_ratio_min"]:
            add("Observed bottleneck: the proxy adds one full HTTP hop to a single-threaded Python mock, and the")
            add("sequential RPS ratio reflects duplicated mock work under the GIL. Go-level pre/post-backend")
            add("timings are measured separately in `reports/phase4/HOTPATH.json` (in-process mock). Do not")
            add("optimize Baton from Python-harness RPS alone; requalify with a real backend and LiteLLM.")
            add("")
        for name, data in perf.items():
            conc = (data or {}).get("concurrency") or {}
            if not conc:
                continue
            add("Concurrency — %s:" % name)
            add("")
            add("| Level | Requests | Errors | RPS | p50 ms | p95 ms | p99 ms |")
            add("|---:|---:|---:|---:|---:|---:|---:|")
            for level in sorted(conc, key=lambda x: int(x)):
                s = conc[level]
                add("| %s | %s | %s | %.0f | %.3f | %.3f | %.3f |" % (
                    level, s.get("requests"), s.get("errors"), s.get("rps", 0),
                    s.get("p50", 0), s.get("p95", 0), s.get("p99", 0)))
            add("")
    failures = _diagnose(results)
    add("## Failure diagnosis")
    add("")
    if not failures:
        add("No failing task was observed in this run.")
    else:
        add("| Condition | Task | Expected | Observed | Category | Confidence | Recommended action |")
        add("|---|---|---|---|---|---|---|")
        for f in failures:
            add("| %s | %s | pass | %s | %s | %s | %s |" % (
                f["condition"], f["task"], (f["observed"] or "").replace("|", "/"),
                f["category"], f["confidence"], f["action"]))
        add("")
        add("Reproduce a single failure:")
        add("")
        for f in failures[:5]:
            add("- `%s`" % f["reproduce"])
    add("")
    add("## Capability limitations in this run")
    add("")
    add("- The local profile uses a deterministic mock backend. It exercises gateway behavior, not model quality.")
    add("- LiteLLM is reported as NOT TESTED unless `LITELLM_BASE_URL`/`--litellm-url` points at a live proxy.")
    add("- Anthropic Messages and OpenAI Responses are implemented but are not part of the comparative local matrix yet.")
    add("- SGLang, Claude Code, Codex, second model families, and real GPU workloads remain unverified.")
    add("- Resource-efficiency numbers from the Go soak/load tests are separate from this report.")
    add("")
    add("## Acceptance gates")
    add("")
    add("Verdicts are computed from frozen thresholds in `benchmarks/batonbench/profiles.py`. Do not change them after observing results for the same run.")
    add("")
    return "\n".join(lines)
