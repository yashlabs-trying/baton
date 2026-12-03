"""Lab command line.

  python3 -I -m lab.cli partitions EVIDENCE_DIR SEALED_DIR      build + validate S/R/H, seal H
  python3 -I -m lab.cli selftest OUT_DIR                          scripted-mock harness self-test (not intelligence evidence)
  python3 -I -m lab.cli run --auth AUTH.json --plan PLAN.json OUT_DIR   live campaign (refuses without authorization)
  python3 -I -m lab.cli analyze OUT_DIR                           paired analysis of verified outcomes

Run from tools/intelligence_lab (python3 -I ignores the cwd, so the launcher adds it to sys.path).
"""
import json
import os
import secrets
import shutil
import sys
import tempfile
from pathlib import Path

from . import adapters, analysis, budget as budget_mod, episode, executor, interventions, tasks_gen

HERE = Path(__file__).resolve().parent


def _validate(task, refs, root):
    ws = executor.initial_workspace(root, task)
    ok0, _, _ = executor.verify(task, ws)
    for rel, content in refs.items():
        p = executor.safe_path(ws, rel)
        os.makedirs(os.path.dirname(p) or ws, exist_ok=True)
        open(p, "w", encoding="utf-8").write(content)
    ok1, reason, _ = executor.verify(task, ws)
    return (not ok0) and ok1, reason


def cmd_partitions(ev_dir, sealed_dir):
    ev, sealed = Path(ev_dir), Path(sealed_dir)
    sealed.mkdir(parents=True, exist_ok=True)
    root = tempfile.mkdtemp(prefix="lab-validate-")
    h_seed = secrets.randbits(48)
    parts = {"S": tasks_gen.build_partition("S", tasks_gen.SEEDS["S"], 4),
             "R": tasks_gen.build_partition("R", tasks_gen.SEEDS["R"], 4),
             "H": tasks_gen.build_partition("H", h_seed, 6)}
    report = {}
    for p, items in parts.items():
        bad = []
        for t, refs in items:
            ok, reason = _validate(t, refs, root)
            if not ok:
                bad.append((t["id"], reason))
        report[p] = {"tasks": len(items), "invalid": bad}
        if bad:
            raise SystemExit("validation failed in %s: %s" % (p, bad[:5]))
    shutil.rmtree(root, ignore_errors=True)
    dev = {"schema": "baton.intelligence_lab.partitions/1",
           "screening": [t for t, _ in parts["S"]], "replication": [t for t, _ in parts["R"]],
           "seeds": {"S": tasks_gen.SEEDS["S"], "R": tasks_gen.SEEDS["R"]}}
    dev["sha256"] = tasks_gen.canonical_sha({"S": dev["screening"], "R": dev["replication"]})
    (ev / "development_partition.json").write_text(json.dumps(dev, indent=1))
    dev_refs = {t["id"]: r for p in ("S", "R") for t, r in parts[p]}
    (sealed / "development_references.json").write_text(json.dumps(dev_refs, indent=1))
    hold = {"schema": "baton.intelligence_lab.sealed_holdout/1", "seed": h_seed, "tasks": [t for t, _ in parts["H"]],
            "references": {t["id"]: r for t, r in parts["H"]}}
    hb = json.dumps(hold, sort_keys=True, separators=(",", ":")).encode()
    (sealed / "sealed_holdout.json").write_bytes(hb)
    import hashlib
    commit = {"schema": "baton.intelligence_lab.holdout_commitment/1", "sha256_of_sealed_file": hashlib.sha256(hb).hexdigest(),
              "task_count": len(parts["H"]), "families": sorted({t["family"] for t, _ in parts["H"]}),
              "per_family": 6, "validated": "reference passes and initial workspace fails for every task (Bubblewrap sandbox for code)",
              "rules": ["Do not open before Stage D.", "Only mechanisms frozen after Stage C may be evaluated.",
                        "One evaluation run per mechanism; no tuning afterwards.",
                        "The template pools are visible in tasks_gen.py; instance values come from a secret seed stored only in the sealed file."],
              "limitation": "The lab author wrote the H template pools; independence is from instance values and phrasing pools, not authorship."}
    (ev / "sealed_holdout_commitment.json").write_text(json.dumps(commit, indent=1))
    hist = json.load(open(tasks_gen.ROOT / "reports/phase13.6-real-validation/frozen_task_manifest.json", encoding="utf-8-sig"))
    tiers = _provisional_tiers()
    manifest = {"schema": "baton.intelligence_lab.task_manifest/1",
                "partitions": {
                    "historical_regression": {"source": "reports/phase13.6-real-validation/frozen_task_manifest.json",
                                              "manifest_sha256": hist.get("manifest_sha256"),
                                              "executed_ids": sorted({t["id"] for t in hist["tasks"] if t.get("execution_block")})},
                    "screening": {"count": len(parts["S"]), "ids": [t["id"] for t, _ in parts["S"]]},
                    "replication": {"count": len(parts["R"]), "ids": [t["id"] for t, _ in parts["R"]]},
                    "sealed_holdout": {"count": len(parts["H"]), "commitment": commit["sha256_of_sealed_file"]}},
                "families": {f: sum(1 for t, _ in parts["S"] if t["family"] == f) for f in sorted({t["family"] for t, _ in parts["S"]})},
                "difficulty_calibration": tiers, "validation": {p: {"tasks": v["tasks"], "invalid": len(v["invalid"])} for p, v in report.items()}}
    (ev / "task_manifest.json").write_text(json.dumps(manifest, indent=1))
    print(json.dumps({"validation": manifest["validation"], "holdout_sha256": commit["sha256_of_sealed_file"]}))


def _provisional_tiers():
    root = tasks_gen.ROOT / "reports/phase13.6-real-validation/evidence"
    fam = {}
    for line in open(root / "agent_direct.jsonl"):
        r = json.loads(line)
        if r["errors"]:
            continue
        f = r["task_id"][0]
        fam.setdefault(f, []).append(r["success"])
    rates = {f: round(sum(v) / len(v), 3) for f, v in fam.items()}
    return {"rule": "tier from Direct-arm success over 3 repeats in Stage B: easy >= 0.67, moderate 0.34-0.66, difficult < 0.34",
            "provisional_basis": "Phase 13.6 Direct success by family prefix (c code, d data, t tool, l long-context, r retrieval)",
            "historical_direct_success_by_prefix": rates}


# ------------------------------------------------------------------ self-test
def _policy_factory(kind):
    """Scripted behaviours that exercise each code path. Not a model."""
    def policy(req):
        msgs = req["messages"]
        tool_msgs = [m for m in msgs if m["role"] == "tool"]
        if kind == "literal_json":
            if not tool_msgs:
                return {"role": "assistant", "content": None, "tool_calls": [_tc("read_file", {"path": "notes.txt"})]}
            if len(tool_msgs) == 1:
                txt = tool_msgs[0]["content"]
                name = txt.split("Service ")[1].split(" ")[0]
                port = int(txt.split("port ")[1].split(".")[0])
                tags = txt.split("Tags: ")[1].split(".")[0].split(", ")
                return {"role": "assistant", "content": None, "tool_calls": [_tc("write_file", {"path": "config.json", "content": repr({"name": name, "port": port, "tags": tags})})]}
            return {"role": "assistant", "content": "done", "tool_calls": None}
        if kind == "premature_stop":
            if not tool_msgs:
                k = req["messages"][1]["content"].split("key ")[1].split(",")[0].split(" ")[0] if "key " in req["messages"][1]["content"] else None
                k = k or [w for w in req["messages"][1]["content"].replace(",", " ").split() if w[:1] in "KQZ" and w[1:].isdigit()][0]
                return {"role": "assistant", "content": None, "tool_calls": [_tc("lookup_record", {"key": k})]}
            last = msgs[-1]
            if last["role"] == "user":  # a completion-contract continuation
                v = json.loads(tool_msgs[-1]["content"])["value"]
                return {"role": "assistant", "content": None, "tool_calls": [_tc("write_file", {"path": "answer.json", "content": json.dumps({"value": v})})]}
            return {"role": "assistant", "content": "The value is known.", "tool_calls": None}
        if kind == "wrong_file":
            if not tool_msgs:
                return {"role": "assistant", "content": None, "tool_calls": [_tc("read_file", {"path": req["messages"][1]["content"].split("Read ")[1].split(" ")[0]})]}
            last = tool_msgs[-1]["content"]
            if "Available files:" in last:
                name = last.split("Available files:\n")[1].split("\n")[0]
                return {"role": "assistant", "content": None, "tool_calls": [_tc("read_file", {"path": name})]}
            if last.startswith("id,item"):
                n = len(last.strip().splitlines()) - 1
                return {"role": "assistant", "content": None, "tool_calls": [_tc("write_file", {"path": "count.json", "content": json.dumps({"rows": n})})]}
            return {"role": "assistant", "content": "cannot find the file", "tool_calls": None}
        return {"role": "assistant", "content": "noop", "tool_calls": None}
    return policy


def _tc(name, args):
    return {"id": adapters.new_call_id(), "type": "function", "function": {"name": name, "arguments": json.dumps(args)}}


def cmd_selftest(out_dir):
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    sinks = {}

    def sink(kind, row):
        sinks.setdefault(kind, []).append(row)
    bc = budget_mod.BudgetController(None, str(out / "physical_attempts.jsonl"))
    rng_tasks = {t["family"]: t for t, _ in tasks_gen.build_partition("S", tasks_gen.SEEDS["S"], 1)}
    root = tempfile.mkdtemp(prefix="lab-selftest-")
    cases = [("literal_json", rng_tasks["ja"], [], False), ("literal_json", rng_tasks["ja"], ["python_literal_json"], True),
             ("premature_stop", rng_tasks["tc"], [], False), ("premature_stop", rng_tasks["tc"], ["completion_contract"], True),
             ("wrong_file", rng_tasks["er"], [], False), ("wrong_file", rng_tasks["er"], ["actionable_errors"], True),
             ("literal_json", rng_tasks["lc"], [{"name": "lexical_prune", "k": 3}], None)]
    results = []
    for kind, task, ivs, expect in cases:
        tr = episode.run(adapters.MockAdapter(_policy_factory(kind)), "mock", "scripted-policy", task, interventions.build(ivs), bc, sink, root)
        results.append({"case": kind, "task": task["id"], "interventions": ivs, "success": tr["success"], "expected": expect,
                        "physical_attempts": tr["usage"]["physical_attempts"], "evidence_class": "harness_selftest"})
    # pruning reduces the effective catalog
    prune = [d for d in sinks.get("effective_request_differences", []) if any(e.get("op") == "prune_tools" for e in d.get("edits", []))]
    # authorization refusal
    refused = False
    try:
        bc.check_endpoint("direct", "http://127.0.0.1:18000/v1", "qwen2.5-7b-instruct-awq")
    except budget_mod.NotAuthorized:
        refused = True
    # budget ceiling
    tiny = budget_mod.BudgetController({"max_physical_calls": 1, "max_prompt_tokens": 10, "max_completion_tokens": 10, "max_inr": 0, "models": ["m"]}, local_models=["m"])
    tiny.admit("m", 5, 5)
    ceiling = False
    try:
        tiny.admit("m", 5, 5)
    except budget_mod.BudgetExceeded:
        ceiling = True
    # statistics sanity: empirical coverage of the paired Newcombe interval (no recalled reference values)
    import random as _r
    rr = _r.Random(5)
    cover = 0
    sims = 3000
    for _ in range(sims):
        cells = [0, 0, 0, 0]
        for _ in range(40):  # true p1=0.55, p2=0.40, positively correlated
            u = rr.random()
            cells[0 if u < 0.30 else 1 if u < 0.55 else 2 if u < 0.65 else 3] += 1
        d0, lo0, hi0 = analysis.newcombe_paired(*cells)
        cover += lo0 <= 0.15 <= hi0
    cov = cover / sims
    checks = {"episodes_as_expected": all(r["expected"] is None or r["success"] == r["expected"] for r in results),
              "pruning_recorded": bool(prune), "unauthorized_endpoint_refused": refused, "budget_ceiling_enforced": ceiling,
              "newcombe_empirical_coverage_n40": round(cov, 4), "newcombe_coverage_ok": 0.93 <= cov <= 0.98,
              "mcnemar_b9_c2": round(analysis.mcnemar_exact(9, 2), 4)}
    for k, rows in sinks.items():
        with open(out / ("%s.jsonl" % k), "w") as f:
            for r in rows:
                f.write(json.dumps(r, default=str) + "\n")
    rep = {"evidence_class": "harness_selftest", "note": "Scripted mock policy; demonstrates harness mechanics only. NOT model intelligence evidence.",
           "cases": results, "checks": checks}
    (out / "selftest_report.json").write_text(json.dumps(rep, indent=1))
    shutil.rmtree(root, ignore_errors=True)
    print(json.dumps(rep["checks"]))
    return 0 if checks["episodes_as_expected"] and checks["pruning_recorded"] and refused and ceiling and checks["newcombe_coverage_ok"] else 1


# ------------------------------------------------------------------ live run
def cmd_run(auth_path, plan_path, out_dir):
    """PLAN.json: {"arms": {"direct": {"base_url":..., "model":...}, ...}, "conditions": [{"arm": "direct",
    "interventions": [...]}, ...], "partition_file": ".../development_partition.json", "partition": "screening",
    "task_filter": {"families": [...]}, "repeats": 3}"""
    if not auth_path or not os.path.exists(auth_path):
        raise SystemExit("refused: live runs need an authorization file (see lab/budget.py)")
    plan = json.load(open(plan_path))
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    local = [a["model"] for a in plan["arms"].values() if a.get("local")]
    bc = budget_mod.BudgetController.from_file(auth_path, str(out / "physical_attempts.jsonl"), local)
    for name, a in plan["arms"].items():
        bc.check_endpoint(name, a["base_url"], a["model"])
    part = json.load(open(plan["partition_file"]))
    tasks = part[plan["partition"]] if plan["partition"] in part else part["tasks"]
    fams = set(plan.get("task_filter", {}).get("families", [])) or None
    tasks = [t for t in tasks if fams is None or t["family"] in fams]
    files = {}

    def sink(kind, row):
        f = files.get(kind) or open(out / ("%s.jsonl" % kind), "a")
        files[kind] = f
        f.write(json.dumps(row, default=str) + "\n")
        f.flush()
    sys.path.insert(0, str(HERE.parent))
    import qwen_tokens
    root = tempfile.mkdtemp(prefix="lab-run-")
    for rep in range(plan.get("repeats", 1)):
        for t in tasks:
            for cond in plan["conditions"]:  # all conditions back-to-back per task: paired, same backend state window
                if cond.get("families") and t["family"] not in cond["families"]:
                    continue
                if rep >= cond.get("repeats", plan.get("repeats", 1)):
                    continue
                a = plan["arms"][cond["arm"]]
                label = cond.get("label") or cond["arm"] + ("+" + "+".join(i if isinstance(i, str) else i["name"] for i in cond.get("interventions", [])) if cond.get("interventions") else "")
                try:
                    tr = episode.run(adapters.make(a), label, a["model"], t, interventions.build(cond.get("interventions")), bc, sink, root,
                                     token_estimator=qwen_tokens.prompt_tokens if a.get("qwen_tokenizer") else None)
                except budget_mod.BudgetExceeded as exc:
                    print("budget stop:", exc, bc.snapshot())
                    return
                sink("experiment_results", {"repeat": rep, "condition": label, "task_id": t["id"], "family": t["family"],
                                            "success": tr["success"], "tokens": tr["usage"]["prompt_tokens"] + tr["usage"]["completion_tokens"],
                                            "physical_attempts": tr["usage"]["physical_attempts"], "wall_ms": tr["wall_ms"]})
    print("done", bc.snapshot())


def cmd_analyze(out_dir, baseline="A_direct", margin=-0.05):
    rows = [json.loads(l) for l in open(Path(out_dir) / "experiment_results.jsonl")]
    outcomes = [dict(arm=r["condition"], task_id=r["task_id"], repeat=r["repeat"], success=r["success"], tokens=r["tokens"]) for r in rows]
    arms = sorted({o["arm"] for o in outcomes} - {baseline})
    comps = analysis.family([analysis.paired(outcomes, a, baseline, margin) for a in arms])
    (Path(out_dir) / "paired_analysis.json").write_text(json.dumps(comps, indent=1, default=str))
    for c in comps:
        print(json.dumps({k: c[k] for k in ("arm", "paired_units", "intervention_wins", "baseline_wins", "diff", "ci95", "mcnemar_p", "holm_p")}))


def main(argv):
    if not argv:
        print(__doc__)
        return 2
    cmd = argv[0]
    if cmd == "partitions":
        return cmd_partitions(argv[1], argv[2])
    if cmd == "selftest":
        return cmd_selftest(argv[1])
    if cmd == "run":
        args = dict(zip(argv[1::2], argv[2::2]))
        return cmd_run(args.get("--auth"), args.get("--plan"), argv[-1])
    if cmd == "analyze":
        return cmd_analyze(argv[1])
    print(__doc__)
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]) or 0)
