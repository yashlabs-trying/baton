"""BatonBench runner: conditions, suites, performance, and evidence capture."""

from __future__ import annotations

import argparse
import json
import os
import statistics
import sys
import time
import traceback
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

from . import adapters, httpclient, tasks, verifiers
from .mock_backend import MockBackend
from .profiles import PROFILES

DEFAULT_SAFE_PROFILE = "local"


def percentile(values, q):
    if not values:
        return 0.0
    ordered = sorted(values)
    idx = int((q / 100.0) * (len(ordered) - 1))
    return ordered[idx]


def summarize(values):
    if not values:
        return {"n": 0, "p50": 0, "p95": 0, "p99": 0, "mean": 0, "max": 0}
    return {
        "n": len(values),
        "p50": percentile(values, 50),
        "p95": percentile(values, 95),
        "p99": percentile(values, 99),
        "mean": sum(values) / len(values),
        "max": max(values),
    }


def unique_token(task, cond):
    return "%s+%s" % (task.scenario, cond.name)


def task_body(task, cond):
    body = task.body(cond.model)
    for msg in body.get("messages", []):
        if isinstance(msg.get("content"), str):
            msg["content"] = msg["content"].replace(
                "batonbench://" + task.scenario, "batonbench://" + unique_token(task, cond))
    return body


def send(cond, task, body=None, headers_override=None, force_body=None):
    headers = cond.headers() if headers_override is None else headers_override
    payload = force_body if force_body is not None else (body if body is not None else task_body(task, cond))
    if task.stream and force_body is None:
        return httpclient.post_stream(cond.chat_url(), payload, headers, timeout=task.timeout)
    return httpclient.post_json(cond.chat_url(), payload, headers, timeout=task.timeout)


def record(results, cond, task, verification, result):
    results.append({
        "condition": cond.name,
        "task": task.id,
        "suite": task.suite,
        "regime": task.regime,
        "partition": task.partition,
        "passed": verification.passed,
        "kind": verification.kind,
        "reason": verification.reason,
        "status": result.status,
        "elapsed_ms": round(result.elapsed_ms, 3),
        "ttft_ms": None if result.ttft_ms is None else round(result.ttft_ms, 3),
        "observed": verification.observed,
    })


def run_standard_tasks(cond, model_tasks, results):
    for task in model_tasks:
        if task.conditions and cond.name not in task.conditions:
            results.append({
                "condition": cond.name, "task": task.id, "suite": task.suite,
                "regime": task.regime, "partition": task.partition, "passed": None,
                "kind": "not_applicable", "reason": "condition not applicable",
                "status": None, "elapsed_ms": None, "ttft_ms": None, "observed": {},
            })
            continue
        headers = cond.headers()
        force = None
        if task.id == "s_auth":
            headers = {}
        elif task.id == "s_oversize":
            force = tasks.oversized_body(cond.model)
        elif task.id == "s_bad_json":
            force = tasks.malformed_body()
        try:
            result = send(cond, task, headers_override=headers, force_body=force)
            verification = verifiers.verify(task, result, cond)
        except Exception as exc:  # noqa: BLE001 - harness errors are evidence
            verification = verifiers.Verification(False, "harness", "harness exception: %s" % exc, {})
            result = httpclient.Result(0, b"", {}, 0, error=str(exc))
        record(results, cond, task, verification, result)


def _assistant_message(calls):
    return {
        "role": "assistant",
        "content": None,
        "tool_calls": [
            {"id": c["id"] or "call_%d" % i, "type": "function",
             "function": {"name": c["name"], "arguments": c["arguments"]}}
            for i, c in enumerate(calls)
        ],
    }


def _tool_messages(calls):
    return [{"role": "tool", "tool_call_id": c["id"] or "call_%d" % i, "content": "ok"}
            for i, c in enumerate(calls)]


def run_agent_task(cond, task, results):
    body = task_body(task, cond)
    headers = cond.headers()
    steps = []
    ok = True
    reason = ""
    first = None
    second = None
    if task.id in ("a_tool_sequence", "a_parallel_sequence"):
        first = httpclient.post_stream(cond.chat_url(), body, headers, timeout=task.timeout)
        canon = verifiers.canonical(first)
        calls = canon.get("tool_calls") or []
        expected = 1 if task.id == "a_tool_sequence" else 2
        if first.status != 200 or canon.get("error_events") or len(calls) != expected:
            ok = False
            reason = "step1: expected %d tool calls, observed %d (status %s)" % (expected, len(calls), first.status)
        else:
            for c in calls:
                try:
                    json.loads(c["arguments"] or "{}")
                except json.JSONDecodeError:
                    ok = False
                    reason = "step1: invalid tool arguments"
            if ok:
                follow = dict(body)
                follow["messages"] = list(body["messages"]) + [_assistant_message(calls)] + _tool_messages(calls)
                second = httpclient.post_stream(cond.chat_url(), follow, headers, timeout=task.timeout)
                canon2 = verifiers.canonical(second)
                expected_text = "AGENT TOOL DONE" if task.id == "a_tool_sequence" else "AGENT PARALLEL DONE"
                if second.status != 200 or canon2.get("error_events") or canon2.get("content") != expected_text:
                    ok = False
                    reason = "step2: content=%r status=%s errors=%s" % (
                        canon2.get("content"), second.status, canon2.get("error_events"))
                steps.append({"step": 2, "observed": canon2})
        steps.insert(0, {"step": 1, "observed": canon})
        result = second or first
    elif task.id == "a_long_text":
        contents = []
        messages = list(body["messages"])
        last = None
        for turn in range(1, 6):
            turn_body = dict(body)
            turn_body["messages"] = messages
            res = httpclient.post_stream(cond.chat_url(), turn_body, headers, timeout=task.timeout)
            canon = verifiers.canonical(res)
            expected = "turn-%d" % turn
            contents.append(canon.get("content"))
            last = res
            if res.status != 200 or canon.get("error_events") or canon.get("content") != expected:
                ok = False
                reason = "turn %d: content=%r status=%s" % (turn, canon.get("content"), res.status)
                break
            messages = messages + [
                {"role": "user", "content": "next"},
                {"role": "assistant", "content": canon.get("content")},
            ]
        steps = [{"turns": contents}]
        result = last or httpclient.Result(0, b"", {}, 0, error="no response")
    else:
        result = httpclient.Result(0, b"", {}, 0, error="unknown agent task")
        ok = False
        reason = "unknown agent task"
    verification = verifiers.Verification(ok, "agent", reason or "agent sequence passed",
                                          {"steps": steps})
    record(results, cond, task, verification, result)


def run_agent_tasks(cond, model_tasks, results):
    for task in model_tasks:
        if task.suite != "agent":
            continue
        try:
            run_agent_task(cond, task, results)
        except Exception as exc:  # noqa: BLE001
            results.append({
                "condition": cond.name, "task": task.id, "suite": task.suite, "regime": task.regime,
                "partition": task.partition, "passed": False, "kind": "harness",
                "reason": "exception: %s" % exc, "status": 0, "elapsed_ms": None, "ttft_ms": None,
                "observed": {"traceback": traceback.format_exc()},
            })


def measure_performance(cond, task, n, levels, total):
    body = task_body(task, cond)
    headers = cond.headers()
    for _ in range(min(20, n)):
        httpclient.post_stream(cond.chat_url(), body, headers, timeout=task.timeout)
    lat = []
    ttft = []
    errors = 0
    error_samples = []
    started = time.perf_counter()
    for _ in range(n):
        res = httpclient.post_stream(cond.chat_url(), body, headers, timeout=task.timeout)
        if res.status != 200 or res.error:
            errors += 1
            if len(error_samples) < 3:
                error_samples.append("status=%s error=%s" % (res.status, res.error))
            continue
        lat.append(res.elapsed_ms)
        if res.ttft_ms is not None:
            ttft.append(res.ttft_ms)
    wall = time.perf_counter() - started
    sequential = summarize(lat)
    sequential.update({
        "errors": errors,
        "error_samples": error_samples,
        "rps": len(lat) / wall if wall else 0,
        "ttft": summarize(ttft),
    })
    concurrency = {}
    for level in levels:
        conc_lat = []
        conc_err = 0
        conc_samples = []

        def one():
            return httpclient.post_stream(cond.chat_url(), body, headers, timeout=task.timeout)

        t0 = time.perf_counter()
        with ThreadPoolExecutor(max_workers=level) as pool:
            for res in pool.map(lambda _: one(), range(total)):
                if res.status != 200 or res.error:
                    conc_err += 1
                    if len(conc_samples) < 3:
                        conc_samples.append("status=%s error=%s body=%s" % (
                            res.status, res.error, res.text[:300].replace("\n", " ")))
                else:
                    conc_lat.append(res.elapsed_ms)
        elapsed = time.perf_counter() - t0
        s = summarize(conc_lat)
        s.update({"concurrency": level, "requests": total, "errors": conc_err,
                  "error_samples": conc_samples,
                  "rps": len(conc_lat) / elapsed if elapsed else 0})
        concurrency[str(level)] = s
    return {"sequential": sequential, "concurrency": concurrency}


def run_performance(conds, model_tasks, profile, perf_out):
    task = next(t for t in model_tasks if t.id == "p_text_stream")
    for cond in conds:
        if not cond.enabled:
            continue
        try:
            perf_out[cond.name] = measure_performance(
                cond, task, profile["perf_requests"], profile["concurrency_levels"],
                profile["concurrency_total"])
        except Exception as exc:  # noqa: BLE001
            perf_out[cond.name] = {"error": str(exc), "traceback": traceback.format_exc()}


def run(profile_name, condition_names, suites, out_dir, task_filter=None, build=True,
        litellm_url=None, allow_qualification=False, allow_championship=False,
        model_override=None, backend_url=None):
    profile = PROFILES[profile_name]
    if profile_name == "qualification" and not allow_qualification:
        raise SystemExit("qualification profile requires --allow-qualification")
    if profile_name == "championship" and not allow_championship:
        raise SystemExit("championship profile is not executed in development; pass --allow-championship only for the scheduled run")

    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    backend_url = backend_url.rstrip("/") if backend_url else ""
    mock = None if backend_url else MockBackend().start()
    target_url = backend_url or mock.url
    conditions = []
    try:
        wanted = condition_names
        if "direct" in wanted:
            conditions.append(adapters.direct_condition(target_url))
        if "litellm" in wanted:
            lc = adapters.litellm_condition()
            if litellm_url:
                lc = adapters.Condition(name="litellm", kind="litellm", base_url=litellm_url,
                                        api_key=os.environ.get("LITELLM_API_KEY", ""),
                                        model=os.environ.get("LITELLM_MODEL", "batonbench-mock"))
            conditions.append(lc)
        if "baton" in wanted:
            try:
                conditions.append(adapters.start_baton(target_url, model_override or "qwen2.5-0.5b-instruct",
                                                        "baton", recovery_enabled=False, retries=0))
            except Exception as exc:  # noqa: BLE001
                conditions.append(adapters.Condition(name="baton", kind="baton", enabled=False,
                                                     reason="startup failed: %s" % exc))
        if "baton_recovery" in wanted:
            try:
                c = adapters.start_baton(target_url, model_override or "qwen2.5-0.5b-instruct",
                                         "baton_recovery", recovery_enabled=True, retries=0)
                c.extra["recovery"] = True
                conditions.append(c)
            except Exception as exc:  # noqa: BLE001
                conditions.append(adapters.Condition(name="baton_recovery", kind="baton", enabled=False,
                                                     reason="startup failed: %s" % exc))
        else:
            for c in conditions:
                if c.name == "baton":
                    c.extra["recovery"] = False
        if "baton" in wanted and "baton_recovery" not in wanted:
            for c in conditions:
                if c.name == "baton":
                    c.extra["recovery"] = False

        enabled = [c for c in conditions if c.enabled]
        manifest = {
            "profile": profile_name,
            "profile_config": profile,
            "conditions": [
                {"name": c.name, "kind": c.kind, "base_url": c.base_url, "enabled": c.enabled,
                 "reason": c.reason, "recovery": bool(c.extra.get("recovery")),
                 "log": str(c.log_path) if c.log_path else None}
                for c in conditions
            ],
            "tasks": [t.__dict__ for t in tasks.TASKS],
            "backend_url": backend_url or "mock",
            "started_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "python": sys.version,
            "platform": sys.platform,
        }
        (out / "manifest.json").write_text(json.dumps(manifest, indent=2), encoding="utf-8")

        selected = [t for t in tasks.TASKS
                    if t.partition in profile["partitions"] and (not task_filter or t.id in task_filter)]
        results = []
        perf = {}
        if "protocol" in suites:
            for cond in enabled:
                run_standard_tasks(cond, [t for t in selected if t.suite == "protocol"], results)
        if "reliability" in suites:
            for cond in enabled:
                run_standard_tasks(cond, [t for t in selected if t.suite == "reliability"], results)
        if "security" in suites:
            for cond in enabled:
                run_standard_tasks(cond, [t for t in selected if t.suite == "security"], results)
        if "recovery" in suites:
            for cond in enabled:
                run_standard_tasks(cond, [t for t in selected if t.suite == "recovery"], results)
        if "agent" in suites:
            for cond in enabled:
                run_agent_tasks(cond, [t for t in selected if t.suite == "agent"], results)
        if "performance" in suites:
            run_performance(enabled, selected, profile, perf)

        (out / "results.json").write_text(json.dumps(results, indent=2), encoding="utf-8")
        (out / "performance.json").write_text(json.dumps(perf, indent=2), encoding="utf-8")
        if mock is not None:
            (out / "mock_state.json").write_text(json.dumps(mock.state.snapshot(), indent=2), encoding="utf-8")
        for cond in conditions:
            if cond.log_path and cond.log_path.exists():
                (out / (cond.name + ".log")).write_text(cond.log_path.read_text(errors="replace"), encoding="utf-8")

        from .report import build_report
        report = build_report(profile_name, conditions, results, perf, profile)
        (out / "REPORT.md").write_text(report, encoding="utf-8")
        print(report)
        return {"out": str(out), "results": results, "performance": perf}
    finally:
        for c in conditions:
            c.close()
        if mock is not None:
            mock.stop()
        adapters.cleanup_workdirs(conditions)


def main(argv=None):
    try:
        sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    except Exception:  # noqa: BLE001
        pass
    parser = argparse.ArgumentParser(prog="batonbench")
    parser.add_argument("--profile", default=DEFAULT_SAFE_PROFILE, choices=sorted(PROFILES))
    parser.add_argument("--conditions", default="direct,baton,baton_recovery")
    parser.add_argument("--suites", default="")
    parser.add_argument("--task", default="")
    parser.add_argument("--out", default="")
    parser.add_argument("--no-build", action="store_true")
    parser.add_argument("--litellm-url", default=None)
    parser.add_argument("--backend-url", default=None,
                        help="real OpenAI-compatible backend for qualification; omit to use the mock")
    parser.add_argument("--model", default=None)
    parser.add_argument("--allow-qualification", action="store_true")
    parser.add_argument("--allow-championship", action="store_true")
    parser.add_argument("--list-tasks", action="store_true")
    args = parser.parse_args(argv)
    if args.list_tasks:
        for t in tasks.TASKS:
            print("%-24s %-12s %-14s %s" % (t.id, t.suite, t.partition, t.scenario))
        return 0
    profile = PROFILES[args.profile]
    suites = [s.strip() for s in args.suites.split(",") if s.strip()] or profile["suites"]
    conds = [c.strip() for c in args.conditions.split(",") if c.strip()]
    task_filter = set(t.strip() for t in args.task.split(",") if t.strip()) or None
    stamp = time.strftime("%Y%m%d-%H%M%S")
    out = args.out or str(Path("reports") / "batonbench" / ("%s-%s" % (args.profile, stamp)))
    run(args.profile, conds, suites, out, task_filter=task_filter, build=not args.no_build,
        litellm_url=args.litellm_url, allow_qualification=args.allow_qualification,
        allow_championship=args.allow_championship, model_override=args.model,
        backend_url=args.backend_url)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

