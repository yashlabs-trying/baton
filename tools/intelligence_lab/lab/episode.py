"""One agent episode under one arm and one intervention set.

Records: the effective request of every physical attempt (sha256 of the client request and
of the model-facing request, plus the edit list), per-attempt usage, every tool execution,
the independent verifier outcome, and the full trajectory. No retries: a transport error
ends the episode and is recorded as such (never retried silently).
"""
import copy
import hashlib
import json
import os
import sys
import time
from pathlib import Path

from . import executor

SYSTEM = ("You are a careful problem-solving agent. Use tools to inspect and change the workspace. "
          "Verification is external; do not merely claim success.")


def sha(x):
    return hashlib.sha256(json.dumps(x, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


def run(adapter, arm, model, task, interventions, budget, sink, root, seed=1337, token_estimator=None):
    ws = executor.initial_workspace(root, task)
    flags = {}
    for iv in interventions:
        flags.update(iv.executor_flags)
    tools = task.get("tools") or executor.TOOLS
    messages = [{"role": "system", "content": SYSTEM}, {"role": "user", "content": task["instruction"]}]
    b = task["execution_budget"]
    ep = {}
    ctx_base = {"task": task, "episode": ep}
    state = {"exists": lambda rel: os.path.exists(executor.safe_path(ws, rel)), "turns_left": b["max_turns"]}
    traj = {"arm": arm, "model": model, "task_id": task["id"], "family": task.get("family"), "partition": task.get("partition"),
            "interventions": [iv.name for iv in interventions], "attempts": [], "events": [], "errors": []}
    usage = {"prompt_tokens": 0, "completion_tokens": 0, "cached_tokens": 0, "physical_attempts": 0}
    t_start = time.time()
    turn = 0
    while turn < b["max_turns"]:
        turn += 1
        state["turns_left"] = b["max_turns"] - turn
        client_req = {"model": model, "messages": copy.deepcopy(messages), "tools": tools, "tool_choice": "auto",
                      "temperature": 0, "max_tokens": b["max_tokens"], "seed": seed}
        ctx = dict(ctx_base, edits=[])
        req = client_req
        for iv in interventions:
            req = iv.transform_request(req, ctx)
        est = token_estimator(req["messages"], req.get("tools")) if token_estimator else 0
        budget.admit(model, est, req["max_tokens"])
        t0 = time.time()
        attempt = {"arm": arm, "model": model, "task_id": task["id"], "turn": turn, "client_request_sha256": sha(client_req),
                   "effective_request_sha256": sha(req), "edits": ctx["edits"], "prompt_tokens_estimate": est,
                   "interventions": traj["interventions"]}
        try:
            resp, meta = adapter.complete(req, timeout=task.get("timeout_seconds", 120))
        except Exception as exc:  # noqa: BLE001 - recorded, never retried
            attempt.update(status="error", error=type(exc).__name__, message=str(exc)[:300], latency_ms=round((time.time() - t0) * 1000, 1))
            traj["errors"].append({"type": "transport", "error": type(exc).__name__})
            traj["attempts"].append(budget.record(attempt))
            usage["physical_attempts"] += 1
            break
        u = resp.get("usage") or {}
        cached = ((u.get("prompt_tokens_details") or {}).get("cached_tokens")) or 0
        attempt.update(status="ok", latency_ms=round((time.time() - t0) * 1000, 1), prompt_tokens=u.get("prompt_tokens"),
                       completion_tokens=u.get("completion_tokens"), cached_tokens=cached, headers=meta.get("headers", {}),
                       finish_reason=resp["choices"][0].get("finish_reason"))
        traj["attempts"].append(budget.record(attempt))
        usage["physical_attempts"] += 1
        for k in ("prompt_tokens", "completion_tokens"):
            usage[k] += u.get(k) or 0
        usage["cached_tokens"] += cached
        sink("effective_request_differences", {"arm": arm, "task_id": task["id"], "turn": turn, "edits": ctx["edits"],
                                                "client_sha256": attempt["client_request_sha256"], "effective_sha256": attempt["effective_request_sha256"]})
        msg = copy.deepcopy(resp["choices"][0]["message"])
        msg = {"role": "assistant", "content": msg.get("content"), "tool_calls": msg.get("tool_calls") or []}
        rctx = dict(ctx_base, edits=[])
        for iv in interventions:
            msg = iv.transform_response(msg, rctx)
        if rctx["edits"]:
            sink("effective_request_differences", {"arm": arm, "task_id": task["id"], "turn": turn, "response_edits": rctx["edits"]})
        messages.append({"role": "assistant", "content": msg["content"],
                         "tool_calls": [{"id": c.get("id"), "type": "function", "function": {"name": c["function"]["name"], "arguments": c["function"]["arguments"]}}
                                        for c in msg["tool_calls"]] or None})
        if not msg["tool_calls"]:
            cont = None
            for iv in interventions:
                cont = cont or iv.episode_policy(state, dict(ctx_base, edits=traj.setdefault("policy_edits", [])))
            if cont:
                messages.append(cont)
                continue
            break
        for c in msg["tool_calls"]:
            try:
                args = json.loads(c["function"]["arguments"])
                if not isinstance(args, dict):
                    raise ValueError("arguments are not an object")
            except Exception as exc:  # noqa: BLE001
                args, out = {}, "ERROR: invalid tool arguments: %s" % exc
                traj["errors"].append({"type": "tool_argument_error", "error": type(exc).__name__})
            else:
                try:
                    out = executor.execute(ws, c["function"]["name"], args, task.get("tool_data", {}), flags)
                except Exception as exc:  # noqa: BLE001
                    out = "ERROR: %s" % exc
                    traj["errors"].append({"type": "tool_error", "error": type(exc).__name__})
            ev = {"turn": turn, "tool": c["function"]["name"], "arguments": args, "output": out[:6000]}
            traj["events"].append(ev)
            sink("tool_execution_results", dict(ev, arm=arm, task_id=task["id"], output_sha256=hashlib.sha256(out.encode()).hexdigest(), output=out[:2000]))
            messages.append({"role": "tool", "tool_call_id": c.get("id"), "content": out[:6000]})
    try:
        ok, reason, observed = executor.verify(task, ws)
    except Exception as exc:  # noqa: BLE001
        ok, reason, observed = False, "verifier exception: %s" % type(exc).__name__, {}
    traj.update(success=bool(ok), reason=reason, observed=observed, turns=turn, usage=usage,
                wall_ms=round((time.time() - t_start) * 1000, 1), messages=messages)
    sink("verified_outcomes", {"arm": arm, "model": model, "task_id": task["id"], "interventions": traj["interventions"],
                               "success": bool(ok), "reason": reason, "partition": task.get("partition"), "family": task.get("family")})
    sink("token_usage", dict(usage, arm=arm, model=model, task_id=task["id"], interventions=traj["interventions"]))
    sink("agent_trajectories", traj)
    return traj
