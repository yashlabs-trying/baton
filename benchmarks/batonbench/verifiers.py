"""Independent outcome verifiers for BatonBench.

Verifiers inspect only the client-observed response. They never call back into
the gateway or trust gateway-reported success.
"""

from __future__ import annotations

import json
from dataclasses import dataclass


@dataclass
class Verification:
    passed: bool
    kind: str
    reason: str
    observed: dict


def canonical(result):
    """Normalize an OpenAI non-stream or BatonBench streaming result."""
    out = {
        "status": result.status,
        "transport_error": result.error,
        "raw_text": result.text,
        "content": "",
        "tool_calls": [],
        "finish": None,
        "usage": None,
        "error_events": [],
        "done": False,
    }
    if result.status == 0:
        return out
    try:
        obj = result.json()
    except Exception:  # noqa: BLE001 - malformed bodies are evidence
        out["error_events"] = [{"code": "invalid_response_json", "message": result.text[:200]}]
        return out
    if isinstance(obj, dict) and obj.get("error"):
        err = obj.get("error") or {}
        out["error_events"] = [{"code": err.get("code", "error"), "message": err.get("message", "")}]
        return out
    if isinstance(obj, dict) and "content" in obj and "error_events" in obj:
        out.update({
            "content": obj.get("content", ""),
            "tool_calls": obj.get("tool_calls", []),
            "finish": obj.get("finish"),
            "usage": obj.get("usage"),
            "error_events": obj.get("error_events", []),
            "done": obj.get("done", False),
        })
        return out
    if isinstance(obj, dict) and obj.get("choices"):
        choice = obj["choices"][0]
        msg = choice.get("message") or {}
        out["content"] = msg.get("content") or ""
        out["finish"] = choice.get("finish_reason")
        out["usage"] = obj.get("usage")
        for i, tc in enumerate(msg.get("tool_calls") or []):
            fn = tc.get("function") or {}
            out["tool_calls"].append({"index": i, "id": tc.get("id", ""), "name": fn.get("name", ""),
                                      "arguments": fn.get("arguments", "")})
        return out
    return out


def _parsed_calls(canon):
    calls = []
    for tc in canon.get("tool_calls") or []:
        raw = tc.get("arguments") or ""
        parsed = None
        valid = True
        try:
            parsed = json.loads(raw) if raw else {}
        except json.JSONDecodeError:
            valid = False
        calls.append({"name": tc.get("name", ""), "args": parsed, "raw": raw, "json_valid": valid})
    return calls


def _error_observed(task, canon):
    exp = task.expect
    lo = exp.get("status_min", 400)
    hi = exp.get("status_max", 599)
    if canon["status"] and lo <= canon["status"] <= hi:
        return True
    if canon.get("error_events"):
        return True
    return False


def _text_is_incomplete(canon):
    return (not canon.get("done")) and canon.get("finish") is None and not canon.get("error_events")


def verify(task, result, condition):
    canon = canonical(result)
    exp = task.expect
    kind = exp.get("kind")
    obs = {
        "status": canon["status"],
        "transport_error": canon["transport_error"],
        "content": canon["content"],
        "tool_calls": _parsed_calls(canon),
        "finish": canon["finish"],
        "usage": canon["usage"],
        "error_events": canon["error_events"],
        "done": canon["done"],
        "ttft_ms": result.ttft_ms,
        "elapsed_ms": result.elapsed_ms,
    }

    recovery_enabled = bool(condition.extra.get("recovery"))
    if canon["transport_error"]:
        if kind == "tool_recovered" and not recovery_enabled and _error_observed(task, canon):
            return Verification(True, "expected_unrecovered", "recovery disabled; typed failure observed", obs)
        if kind in ("error", "error_no_secret", "stream_failure") and _error_observed(task, canon):
            return Verification(True, kind, "observed transport failure", obs)
        return Verification(False, kind or "unknown", "transport failure: %s" % canon["transport_error"], obs)

    if exp.get("must_not_contain"):
        needle = exp["must_not_contain"]
        if needle in canon["raw_text"] or any(needle in (e.get("message") or "") for e in canon["error_events"]):
            return Verification(False, "secret_leak", "secret appeared in response", obs)

    if kind == "error":
        if _error_observed(task, canon):
            return Verification(True, kind, "typed error observed", obs)
        return Verification(False, kind, "expected error, observed status=%s" % canon["status"], obs)

    if kind == "error_no_secret":
        if _error_observed(task, canon):
            return Verification(True, kind, "typed error without secret", obs)
        return Verification(False, kind, "expected error", obs)

    if kind == "stream_failure":
        if _error_observed(task, canon) or _text_is_incomplete(canon):
            return Verification(True, kind, "stream failure was observable", obs)
        return Verification(False, kind, "stream appeared complete after a fault", obs)

    if canon["status"] and canon["status"] >= 400:
        return Verification(False, kind or "unknown", "unexpected status %s" % canon["status"], obs)
    if canon["error_events"]:
        return Verification(False, kind or "unknown", "gateway emitted an error event", obs)

    if kind == "text":
        if canon["content"] != exp.get("content"):
            return Verification(False, kind, "content mismatch", obs)
        if exp.get("require_usage", True) and canon["usage"] is None:
            return Verification(False, kind, "usage missing", obs)
        return Verification(True, kind, "content exact", obs)

    if kind == "tools":
        return _verify_tools(task, canon, obs, require_recovery=False)

    if kind == "tool_recovered":
        if recovery_enabled:
            return _verify_tools(task, canon, obs, require_recovery=True)
        # Deterministic repair is not recovery-by-inference. If it produced the
        # exact valid call, record that separately from R4 success.
        local = _verify_tools(task, canon, obs, require_recovery=False)
        if local.passed:
            return Verification(True, "tools_deterministic", "deterministic repair produced a valid call", obs)
        if _error_observed(task, canon):
            return Verification(True, "expected_unrecovered", "recovery disabled; typed failure observed", obs)
        calls = _parsed_calls(canon)
        if calls and not all(c["json_valid"] for c in calls):
            return Verification(True, "expected_unrecovered", "recovery disabled; malformed call observed", obs)
        return Verification(False, "tool_recovered", "unexpected success without recovery", obs)

    return Verification(False, kind or "unknown", "no verifier for expectation %r" % kind, obs)


def _verify_tools(task, canon, obs, require_recovery):
    exp = task.expect
    expected = exp.get("tools") or []
    calls = _parsed_calls(canon)
    if len(calls) != len(expected):
        return Verification(False, "tools", "tool count %d != %d" % (len(calls), len(expected)), obs)
    for got, want in zip(calls, expected):
        if got["name"] != want["name"]:
            return Verification(False, "tools", "tool name %r != %r" % (got["name"], want["name"]), obs)
        if not got["json_valid"]:
            return Verification(False, "tools", "tool arguments are not valid JSON", obs)
        if got["args"] != want["args"]:
            return Verification(False, "tools", "tool arguments mismatch", obs)
    if canon["finish"] not in ("tool_calls", "tool_use", None):
        return Verification(False, "tools", "finish reason %r" % canon["finish"], obs)
    if exp.get("require_usage", True) and canon["usage"] is None:
        return Verification(False, "tools", "usage missing", obs)
    return Verification(True, "tools", "tool calls exact", obs)
