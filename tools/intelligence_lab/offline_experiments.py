"""Offline experiments (Stage A). No model is called. Every number here is either an
exact token count (Qwen2.5 template + tokenizer, calibrated 347/347 exact against
vLLM usage) or a count over recorded historical trajectories. None of it is
evidence of improved model capability; quality effects stay PENDING_LIVE.

usage: offline_experiments.py OUT_DIR
"""
import ast
import json
import os
import random
import statistics as st
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path.insert(0, str(HERE))
import qwen_tokens as q  # noqa: E402

EV136 = ROOT / "reports/phase13.6-real-validation/evidence"
MANIFEST = json.load(open(ROOT / "reports/phase13.6-real-validation/frozen_task_manifest.json", encoding="utf-8-sig"))
TASKS = {t["id"]: t for t in MANIFEST["tasks"]}
SYS = ("You are a careful problem-solving agent. Use tools to inspect and change the workspace. "
       "Verification is external; do not merely claim success.")
ARMS = ("direct", "litellm", "baton_off", "baton_masi")
BLOCK = 16  # vLLM default KV block size; prefix caching reuses whole blocks only


def runner_tools():
    sys.path.insert(0, str(ROOT / "research/benchmarks/phase13_7"))
    from runner import TOOLS, drop_root_ap_false  # noqa
    return TOOLS, drop_root_ap_false


TOOLS, DROP_AP = runner_tools()


def composio_tools():
    out = []
    for line in open(ROOT / "reports/phase12-ultimate5h/evidence/composio_schemas.jsonl", encoding="utf-8-sig"):
        r = json.loads(line)
        params = r.get("input_parameters") or {"type": "object", "properties": {}}
        out.append({"type": "function", "function": {"name": r["slug"], "description": r.get("name", ""),
                                                      "parameters": params}})
    return out


def trajectories(arm):
    rows = []
    for line in open(EV136 / ("agent_%s.jsonl" % arm), encoding="utf-8"):
        rows.append(json.loads(line))
    return rows


def rebuild(r, tools, mask_keep=None, shuffle_seed=None):
    """Return the list of per-call prompts (as token id lists) for a recorded trajectory.
    Assistant prose was not recorded; tool outputs were stored truncated to 1000 chars."""
    t = TASKS[r["task_id"]]
    msgs = [{"role": "system", "content": SYS}, {"role": "user", "content": t["instruction"]}]
    turns = sorted({e["turn"] for e in r["events"]})
    prompts = []
    rng = random.Random(shuffle_seed)
    for i in range(r["turns"]):
        view = msgs
        if mask_keep is not None:
            tool_idx = [k for k, m in enumerate(msgs) if m["role"] == "tool"]
            old = set(tool_idx[:-mask_keep]) if mask_keep else set(tool_idx)
            view = [dict(m, content="[earlier tool output omitted]") if k in old else m for k, m in enumerate(msgs)]
        tl = list(tools)
        if shuffle_seed is not None:
            rng.shuffle(tl)
        prompts.append(q.ENC.encode(q.render(view, tl), allowed_special="all"))
        if i < len(turns):
            evs = [e for e in r["events"] if e["turn"] == turns[i]]
            msgs.append({"role": "assistant", "content": None, "tool_calls": [
                {"id": "x", "type": "function", "function": {"name": e["tool"], "arguments": json.dumps(e["arguments"])}}
                for e in evs]})
            for e in evs:
                msgs.append({"role": "tool", "content": e["output"]})
    return prompts


def common_prefix(a, b):
    n = 0
    for x, y in zip(a, b):
        if x != y:
            break
        n += 1
    return n


# ---------------------------------------------------------------- experiments
def ox01_calibration():
    cap = json.load(open(ROOT / "reports/intelligence-lab/evidence/tokenizer_calibration_captures.json"))["summary"]
    sys.path.insert(0, str(HERE))
    rows = q.validate(str(EV136), str(ROOT / "reports/phase13.6-real-validation/frozen_task_manifest.json"))
    res = [r["recorded"] - r["reconstructed"] for r in rows]
    return {"id": "OX01", "family": "P", "title": "Exact Qwen2.5 prompt-token accounting",
            "captured_calls": cap, "trajectory_reconstruction": {
                "comparable": len(rows), "exact": sum(d == 0 for d in res), "negative_residuals": sum(d < 0 for d in res),
                "median_residual": st.median(res), "max_residual": max(res),
                "interpretation": "All residuals are >= 0: the 13.6 runner did not log assistant prose sent with tool calls."},
            "status": "VERIFIED_OFFLINE_MEASUREMENT"}


def ox02_catalog_size(comp):
    msgs = [{"role": "system", "content": SYS}, {"role": "user", "content": TASKS["c01"]["instruction"]}]
    base_no_tools = q.prompt_tokens(msgs, None)
    core = q.prompt_tokens(msgs, TOOLS)
    sizes = [5, 10, 25, 50, 100, 150, 200, 250]
    out = []
    for n in sizes:
        vals = []
        for seed in range(5):
            extra = random.Random(1000 + seed).sample(comp, n - len(TOOLS))
            vals.append(q.prompt_tokens(msgs, TOOLS + extra))
        out.append({"catalog_size": n, "prompt_tokens_mean": round(st.mean(vals), 1), "min": min(vals), "max": max(vals),
                    "tool_tokens_mean": round(st.mean(vals) - base_no_tools, 1)})
    per_tool = [(o["tool_tokens_mean"] - (core - base_no_tools)) / (o["catalog_size"] - 4) for o in out]
    calls = [r["turns"] for r in trajectories("direct") if not r["errors"]]
    mean_calls = st.mean(calls)
    return {"id": "OX02", "family": "T", "title": "Prompt tokens vs tool-catalog size (real Composio schemas)",
            "base_prompt_without_tools": base_no_tools, "base_prompt_4_core_tools": core,
            "per_size": out, "mean_tokens_per_added_tool": round(st.mean(per_tool), 1),
            "mean_model_calls_per_episode_direct_13_6": round(mean_calls, 2),
            "status": "VERIFIED_OFFLINE_MEASUREMENT",
            "caveat": "Composio schemas carry no top-level descriptions in the corpus snapshot; real catalogs with descriptions are larger."}


def ox03_oracle_and_deferred(comp, ox02):
    msgs = [{"role": "system", "content": SYS}, {"role": "user", "content": TASKS["c01"]["instruction"]}]
    core = q.prompt_tokens(msgs, TOOLS)
    search_tool = {"type": "function", "function": {"name": "search_tools", "description": "Search the tool catalog by keyword and load matching tools.",
                                                    "parameters": {"type": "object", "properties": {"query": {"type": "string"}}, "required": ["query"]}}}
    deferred_req = q.prompt_tokens(msgs, TOOLS + [search_tool])
    calls = ox02["mean_model_calls_per_episode_direct_13_6"]
    rows = []
    for o in ox02["per_size"]:
        n = o["catalog_size"]
        full = o["prompt_tokens_mean"]
        # deferred: one extra model call (the search) whose response loads k=3 schemas into context
        loaded = random.Random(7).sample(comp, 3)
        loaded_tokens = q.count("\n".join(json.dumps(t) for t in loaded))
        episode_full = full * calls
        episode_oracle = core * calls
        episode_def = deferred_req * (calls + 1) + loaded_tokens * calls + 40  # +40 ≈ the search call/response wrapper
        rows.append({"catalog_size": n, "per_request_full": full, "per_request_oracle_core": core,
                     "episode_prompt_tokens_full": round(episode_full), "episode_oracle": round(episode_oracle),
                     "episode_deferred_estimate": round(episode_def),
                     "oracle_saving_pct": round(100 * (1 - episode_oracle / episode_full), 1),
                     "deferred_saving_pct": round(100 * (1 - episode_def / episode_full), 1),
                     "deferred_extra_model_calls": 1})
    breakeven = next((r["catalog_size"] for r in rows if r["deferred_saving_pct"] > 0), None)
    return {"id": "OX03", "family": "T", "title": "Oracle subset and deferred discovery: token upper bounds",
            "rows": rows, "deferred_breakeven_catalog_size": breakeven,
            "status": "VERIFIED_OFFLINE_MEASUREMENT (tokens only); selection quality PENDING_LIVE",
            "caveat": "Oracle is an upper bound (perfect selection). Deferred discovery adds one physical model call and is agent-visible (Level 3) unless emulated."}


def ox04_representation():
    msgs = [{"role": "system", "content": SYS}, {"role": "user", "content": TASKS["d02"]["instruction"]}]
    base = q.prompt_tokens(msgs, TOOLS)
    nodesc = [{"type": "function", "function": {k: v for k, v in t["function"].items() if k != "description"}} for t in TOOLS]
    write_json = {"type": "function", "function": {"name": "write_json", "description": "Write a JSON value to a file. The value is serialized by the tool.",
                                                   "parameters": {"type": "object", "properties": {"path": {"type": "string"}, "value": {"type": "object"}},
                                                                  "required": ["path", "value"]}}}
    rev = [{"type": "function", "function": dict(t["function"], parameters=dict(t["function"]["parameters"], properties=dict(reversed(list(t["function"]["parameters"]["properties"].items())))))} for t in TOOLS]
    v = {"baseline_4_tools": base, "strip_additionalProperties_false (MASI)": q.prompt_tokens(msgs, DROP_AP(TOOLS)),
         "no_descriptions": q.prompt_tokens(msgs, nodesc), "property_order_reversed": q.prompt_tokens(msgs, rev),
         "plus_write_json_typed_tool": q.prompt_tokens(msgs, TOOLS + [write_json]),
         "compact_system_prompt": q.prompt_tokens([{"role": "system", "content": "Use tools. Verification is external."}, msgs[1]], TOOLS)}
    return {"id": "OX04", "family": "G", "title": "Exact per-request token cost of representation variants",
            "prompt_tokens": v, "delta_vs_baseline": {k: x - base for k, x in v.items()},
            "status": "VERIFIED_OFFLINE_MEASUREMENT (cost only); quality PENDING_LIVE"}


def ox05_prefix_stability():
    rows = []
    for r in trajectories("direct"):
        if r["errors"] or r["turns"] < 2:
            continue
        tools = TASKS[r["task_id"]]["tools"] or TOOLS
        for mode, seed in (("stable", None), ("shuffled_per_request", 11)):
            ps = rebuild(r, tools, shuffle_seed=seed)
            tot = sum(len(p) for p in ps)
            reuse = sum((common_prefix(ps[i - 1], ps[i]) // BLOCK) * BLOCK for i in range(1, len(ps)))
            rows.append({"task_id": r["task_id"], "mode": mode, "calls": len(ps), "prompt_tokens": tot, "block_reusable_tokens": reuse})
    agg = {}
    for mode in ("stable", "shuffled_per_request"):
        rs = [x for x in rows if x["mode"] == mode]
        agg[mode] = {"trajectories": len(rs), "prompt_tokens": sum(x["prompt_tokens"] for x in rs),
                     "reusable": sum(x["block_reusable_tokens"] for x in rs)}
        agg[mode]["reusable_pct"] = round(100 * agg[mode]["reusable"] / agg[mode]["prompt_tokens"], 1)
    return {"id": "OX05", "family": "P", "title": "Prefix-cache reuse: stable vs per-request shuffled tool order",
            "aggregate": agg, "status": "VERIFIED_OFFLINE_MEASUREMENT (upper bound of a client defect; frequency of tool-order instability in real clients UNKNOWN)"}


def ox06_observation_masking():
    agg = {}
    for keep in (None, 2, 1):
        tot = 0
        n = 0
        for r in trajectories("direct"):
            if r["errors"]:
                continue
            tools = TASKS[r["task_id"]]["tools"] or TOOLS
            tot += sum(len(p) for p in rebuild(r, tools, mask_keep=keep))
            n += 1
        agg["full" if keep is None else "keep_last_%d" % keep] = tot
    full = agg["full"]
    return {"id": "OX06", "family": "C", "title": "Observation masking on recorded 13.6 trajectories (Direct)",
            "episode_prompt_tokens": agg, "saving_pct": {k: round(100 * (1 - v / full), 1) for k, v in agg.items()},
            "status": "VERIFIED_OFFLINE_MEASUREMENT (lower bound: logged outputs truncated at 1000 chars); quality PENDING_LIVE",
            "contract_note": "Masking rewrites client-supplied history: Level 2 (authorized) only."}


def _verifier_ok(task, value):
    spec = task["verifier"]
    if spec["kind"] == "json_subset":
        return isinstance(value, dict) and all(value.get(k) == w for k, w in spec["expected"].items())
    if spec["kind"] == "json_exact":
        return value == spec["expected"]
    return False


def ox07_typed_artifact():
    rows = []
    forensic = [json.loads(l) for l in open(ROOT / "reports/intelligence-lab/evidence/historical_failure_forensics.jsonl")]
    nonjson = {(r["file"].split("/")[-1], r["task_id"]) for r in forensic if r["class"] == "non_json_artifact" and "phase13.6" in r["file"]}
    for arm in ARMS:
        for r in trajectories(arm):
            if ("agent_%s.jsonl" % arm, r["task_id"]) not in nonjson:
                continue
            task = TASKS[r["task_id"]]
            path = task["verifier"].get("path")
            writes = [e for e in r["events"] if e["tool"] == "write_file" and e["arguments"].get("path") == path]
            parsed, how = None, "no_write_to_target"
            if writes:
                content = writes[-1]["arguments"].get("content", "")
                try:
                    parsed, how = json.loads(content), "json"
                    if isinstance(parsed, str):
                        parsed, how = ast.literal_eval(parsed), "json_string_of_python_literal"
                except Exception:
                    try:
                        parsed, how = ast.literal_eval(content), "python_literal"
                    except Exception:
                        how = "unparseable"
            rows.append({"arm": arm, "task_id": r["task_id"], "representation": how,
                         "value_would_pass_verifier": _verifier_ok(task, parsed) if parsed is not None else False})
    return {"id": "OX07", "family": "G", "title": "Typed JSON artifact counterfactual on non-JSON failures (13.6 fresh)",
            "rows": rows, "non_json_trajectories": len(rows),
            "semantically_correct_but_unserialized": sum(r["value_would_pass_verifier"] for r in rows),
            "status": "COUNTERFACTUAL_UPPER_BOUND (assumes the model emits the same value through a typed tool); PENDING_LIVE"}


def ox08_completion_contract():
    rows = []
    for arm in ARMS:
        for r in trajectories(arm):
            t = TASKS[r["task_id"]]
            if r["success"] or r["errors"]:
                continue
            missing = r["reason"].startswith("missing file")
            budget = t["execution_budget"]["max_turns"]
            rows.append({"arm": arm, "task_id": r["task_id"], "missing_artifact": missing,
                         "turns": r["turns"], "max_turns": budget, "turns_left": budget - r["turns"],
                         "last_tool": r["events"][-1]["tool"] if r["events"] else None,
                         "prompt_tokens": r["usage"]["prompt_tokens"], "reason": r["reason"][:80]})
    miss = [x for x in rows if x["missing_artifact"]]
    eligible = [x for x in miss if x["turns_left"] > 0]
    succ = {arm: [r for r in trajectories(arm) if r["success"]] for arm in ARMS}
    allr = {arm: trajectories(arm) for arm in ARMS}
    econ = {}
    for arm in ARMS:
        tok = sum(r["usage"]["total_tokens"] for r in allr[arm])
        s = len(succ[arm])
        trig = [x for x in eligible if x["arm"] == arm]
        # one corrective continuation costs ≈ the last prompt (≈ prompt_tokens/turns * ~1.3 growth) + completion budget
        cont_cost = sum(x["prompt_tokens"] / max(x["turns"], 1) * 1.3 + 300 for x in trig)
        base_tps = tok / s if s else None
        # break-even rescue fraction p: (tok + cont_cost)/(s + p*len(trig)) <= tok/s
        p = (cont_cost * s / tok) / len(trig) if trig and s else None
        econ[arm] = {"successes": s, "tokens": tok, "tokens_per_verified_success": round(base_tps) if base_tps else None,
                     "eligible_triggers": len(trig), "estimated_continuation_tokens": round(cont_cost),
                     "breakeven_rescue_fraction": round(p, 3) if p else None,
                     "max_success_gain_if_all_rescued": len(trig)}
    return {"id": "OX08", "family": "E", "title": "Completion-contract opportunity and break-even economics",
            "failures_without_transport_error": len(rows), "missing_artifact_at_stop": len(miss),
            "eligible_within_turn_budget": len(eligible), "economics_by_arm": econ, "rows": rows,
            "status": "UPPER_BOUND + BREAK-EVEN (offline); rescue rate PENDING_LIVE"}


def ox09_compute_in_head():
    rows = []
    for arm in ARMS:
        for r in trajectories(arm):
            if r["success"] or not r["reason"].startswith("key "):
                continue
            ran = any(e["tool"] == "run_python" for e in r["events"])
            rows.append({"arm": arm, "task_id": r["task_id"], "used_run_python": ran, "reason": r["reason"][:90]})
    return {"id": "OX09", "family": "E", "title": "Wrong-value failures: was the value computed by code or by the model?",
            "wrong_value_failures": len(rows), "without_any_run_python": sum(not x["used_run_python"] for x in rows),
            "rows": rows, "status": "DESCRIPTIVE (historical)"}


def ox10_tool_error_stops():
    rows = []
    for arm in ARMS:
        for r in trajectories(arm):
            if r["success"] or not r["events"]:
                continue
            last = r["events"][-1]
            o = last["output"]
            err = o.startswith("ERROR") or "No such file" in o or "not found" in o.lower() or "Traceback" in o
            if err:
                rows.append({"arm": arm, "task_id": r["task_id"], "last_tool": last["tool"], "output_head": o[:100]})
    return {"id": "OX10", "family": "E", "title": "Failures whose final observation was a tool error",
            "count": len(rows), "rows": rows, "status": "DESCRIPTIVE (historical)"}


def _strip_annotations(x):
    if isinstance(x, dict):
        return {k: _strip_annotations(v) for k, v in x.items() if k not in ("title", "examples")}
    if isinstance(x, list):
        return [_strip_annotations(v) for v in x]
    return x


def ox11_schema_compaction(comp):
    full = [q.count(json.dumps(t, ensure_ascii=False)) for t in comp]
    comp2 = [{"type": "function", "function": dict(t["function"], parameters=_strip_annotations(t["function"]["parameters"]))} for t in comp]
    small = [q.count(json.dumps(t, ensure_ascii=False)) for t in comp2]
    msgs = [{"role": "system", "content": SYS}, {"role": "user", "content": TASKS["c01"]["instruction"]}]
    rows = []
    for n in (25, 50, 100, 150):
        idx = random.Random(42).sample(range(len(comp)), n)
        a = q.prompt_tokens(msgs, [comp[i] for i in idx])
        b = q.prompt_tokens(msgs, [comp2[i] for i in idx])
        rows.append({"catalog_size": n, "prompt_tokens": a, "compacted": b, "saving_pct": round(100 * (1 - b / a), 1),
                     "fits_32k_with_1200_output": {"original": a + 1200 <= 32768, "compacted": b + 1200 <= 32768}})
    lim_o = lim_c = 0
    order = random.Random(43).sample(range(len(comp)), len(comp))
    tot_o = tot_c = q.prompt_tokens(msgs, None)
    for i in order:
        tot_o += full[i] + 1
        tot_c += small[i] + 1
        if tot_o + 1200 + 150 <= 32768:
            lim_o += 1
        if tot_c + 1200 + 150 <= 32768:
            lim_c += 1
    return {"id": "OX11", "family": "T", "title": "Non-semantic schema annotations (title/examples) in real Composio schemas",
            "tools": len(comp), "tokens_per_tool_mean": round(st.mean(full), 1), "compacted_mean": round(st.mean(small), 1),
            "saving_pct_all_tools": round(100 * (1 - sum(small) / sum(full)), 1), "rows": rows,
            "max_tools_in_32k_context": {"original": lim_o, "compacted": lim_c},
            "status": "VERIFIED_OFFLINE_MEASUREMENT (tokens); selection quality PENDING_LIVE",
            "contract_note": "title/examples are JSON-Schema annotations without validation semantics; removal requires authorization (Level 2)."}


def ox12_masking_cache_and_dedup():
    agg = {}
    def run(label, **kw):
        tot = reuse = 0
        for r in trajectories("direct"):
            if r["errors"]:
                continue
            tools = TASKS[r["task_id"]]["tools"] or TOOLS
            ps = rebuild(r, tools, **kw)
            tot += sum(len(p) for p in ps)
            reuse += sum((common_prefix(ps[i - 1], ps[i]) // BLOCK) * BLOCK for i in range(1, len(ps)))
        agg[label] = {"prompt_tokens": tot, "block_reusable": reuse, "uncached": tot - reuse}
    run("full")
    run("mask_keep_last_2", mask_keep=2)
    run("mask_keep_last_1", mask_keep=1)
    base = agg["full"]["uncached"]
    for v in agg.values():
        v["uncached_vs_full_pct"] = round(100 * (v["uncached"] / base - 1), 1)
    # repeated identical observations and JSON minification
    rep = rep_tok = js = js_saved = 0
    for arm in ARMS:
        for r in trajectories(arm):
            seen = set()
            for e in r["events"]:
                o = e["output"]
                if (e["tool"], o) in seen and len(o) > 20:
                    rep += 1
                    rep_tok += q.count(o)
                seen.add((e["tool"], o))
                try:
                    v = json.loads(o)
                    if isinstance(v, (dict, list)):
                        js += 1
                        js_saved += q.count(o) - q.count(json.dumps(v, separators=(",", ":"), ensure_ascii=False))
                except Exception:
                    pass
    return {"id": "OX12", "family": "C", "title": "Masking versus prefix caching; repeated and JSON observations",
            "direct_episode_totals": agg,
            "repeated_identical_observations": {"count": rep, "tokens": rep_tok},
            "json_observations": {"count": js, "tokens_saved_by_minify": js_saved},
            "status": "VERIFIED_OFFLINE_MEASUREMENT (lower bound, outputs truncated in logs); quality PENDING_LIVE"}


def main(out_dir):
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    comp = composio_tools()
    res = [ox01_calibration()]
    ox02 = ox02_catalog_size(comp)
    res += [ox02, ox03_oracle_and_deferred(comp, ox02), ox04_representation(), ox05_prefix_stability(),
            ox06_observation_masking(), ox07_typed_artifact(), ox08_completion_contract(), ox09_compute_in_head(),
            ox10_tool_error_stops(), ox11_schema_compaction(comp), ox12_masking_cache_and_dedup()]
    with open(out / "offline_experiment_results.json", "w") as f:
        json.dump({"schema": "baton.intelligence_lab.offline/1", "tokenizer": "qwen2.5 (qwen.tiktoken sha256 b2b1b8df…, 22 specials)",
                   "experiments": res}, f, indent=1)
    for r in res:
        brief = {k: v for k, v in r.items() if k not in ("rows",)}
        print(json.dumps(brief)[:700])


if __name__ == "__main__":
    main(sys.argv[1])
