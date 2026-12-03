"""Assemble the remaining machine-readable evidence files from the offline results.
Live-only files are created empty (0 rows): no live experiment was authorized or run.

usage: build_evidence.py EVIDENCE_DIR
"""
import json
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path.insert(0, str(HERE))

LIVE_ONLY = ["effective_request_differences.jsonl", "experiment_results.jsonl", "agent_trajectories.jsonl", "token_usage.jsonl",
             "physical_attempts.jsonl", "tool_execution_results.jsonl", "verified_outcomes.jsonl"]


def main(ev_dir):
    ev = Path(ev_dir)
    ox = {e["id"]: e for e in json.load(open(ev / "offline_experiment_results.json"))["experiments"]}
    hyp = json.load(open(ev / "hypothesis_registry.json"))["hypotheses"]
    import resource_estimate as re_
    # ---------------- experiment registry
    exps = [{"id": k, "stage": "A", "family": v["family"], "title": v["title"], "status": "EXECUTED_OFFLINE",
             "result_status": v["status"], "live_inference": False} for k, v in ox.items()]
    for label, ivs, fams, reps in re_.STAGE_B:
        exps.append({"id": "B-" + label, "stage": "B", "conditions": label, "interventions": ivs, "families": fams, "repeats": reps,
                     "partition": "screening", "model": "qwen2.5-7b-instruct-awq", "status": "PLANNED_NOT_AUTHORIZED", "live_inference": True})
    for st, desc in (("C", "replicate up to 8 Stage B survivors on the replication partition"),
                     ("D", "3-5 finalists once on the sealed holdout"),
                     ("E", "combined finalists on the replication partition"),
                     ("X", "cross-model: finalists on gemini-3.1-flash-lite and qwen3-30b-a3b-instruct-2507 (R + H, 1 repeat)")):
        exps.append({"id": "%s-campaign" % st, "stage": st, "description": desc, "status": "PLANNED_NOT_AUTHORIZED", "live_inference": True})
    exps.append({"id": "SELFTEST", "stage": "harness", "status": "EXECUTED (scripted mock; not intelligence evidence)", "live_inference": False})
    (ev / "experiment_registry.json").write_text(json.dumps({"schema": "baton.intelligence_lab.experiments/1", "experiments": exps}, indent=1))
    # ---------------- runtime manifest
    import qwen_tokens as q
    import hashlib
    tk = hashlib.sha256(open(HERE / "data/qwen.tiktoken", "rb").read()).hexdigest()
    tpl = hashlib.sha256(open(ROOT / "profiles/models/qwen2.5-7b-instruct-awq/chat_template.jinja", "rb").read()).hexdigest()
    rt = {"schema": "baton.intelligence_lab.runtime/1",
          "historical_runtime": {"model": "Qwen/Qwen2.5-7B-Instruct-AWQ (served as qwen2.5-7b-instruct-awq)", "server": "vLLM 0.10.2",
                                 "tool_parser": "hermes", "gpu": "NVIDIA RTX 2000 Ada 16 GB (Phases 12-13.6)", "context_limit": 32768},
          "offline_tokenizer": {"file": "tools/intelligence_lab/data/qwen.tiktoken", "sha256": tk, "source": "dashscope 1.24.0 wheel (PyPI)",
                                "special_tokens": len(q.SPECIALS), "calibration": ox["OX01"]["captured_calls"]},
          "chat_template": {"file": "profiles/models/qwen2.5-7b-instruct-awq/chat_template.jinja", "sha256": tpl},
          "hosted_candidates": {k: v for k, v in {**re_.HOSTED, **re_.HOSTED_OPTIONAL}.items()},
          "hosted_catalog_source": "reports/phase12-ultimate5h/evidence/model_catalog_snapshot.json (model ids taken verbatim; not re-queried)",
          "live_runtime_used_in_this_lab": None}
    (ev / "model_runtime_manifest.json").write_text(json.dumps(rt, indent=1))
    # ---------------- negative results
    neg = [
        {"id": "G7b", "kind": "historical_live", "finding": "MASI always-on did not generalize to fresh tasks", "evidence": "13.6: 7/27 vs Direct 10/27, McNemar p=0.375", "classification": "NO MEASURABLE BENEFIT"},
        {"id": "C1a", "kind": "offline_exact", "finding": "Observation masking saves only 1.4% (keep 2) / 3.9% (keep 1) prompt tokens on these tasks",
         "evidence": ox["OX06"]["saving_pct"]},
        {"id": "O04", "kind": "offline_exact", "finding": "Observation masking increases uncached (recomputed) prompt tokens because it breaks prefix reuse",
         "evidence": {k: v["uncached_vs_full_pct"] for k, v in ox["OX12"]["direct_episode_totals"].items()}},
        {"id": "T6a", "kind": "offline_exact", "finding": "Deferred discovery costs more tokens than the full catalog below ~10 tools",
         "evidence": next(r for r in ox["OX03"]["rows"] if r["catalog_size"] == 5)},
        {"id": "E9a", "kind": "historical", "finding": "Compute-offload nudge has no target: wrong values mostly followed run_python use",
         "evidence": {"wrong_value_failures": ox["OX09"]["wrong_value_failures"], "without_run_python": ox["OX09"]["without_any_run_python"]}},
        {"id": "G5a", "kind": "offline_exact", "finding": "History argument representation needs no intervention: vLLM already renders parsed objects (347/347 exact)",
         "evidence": ox["OX01"]["captured_calls"]},
        {"id": "E5a", "kind": "literature", "finding": "Intrinsic self-correction without external feedback does not help reasoning", "evidence": "Huang et al. 2023 (arXiv 2310.01798)"},
        {"id": "OX01-trajectory", "kind": "measurement", "finding": "Historical trajectory logs cannot reproduce exact usage (assistant prose not logged; outputs truncated)",
         "evidence": ox["OX01"]["trajectory_reconstruction"]},
        {"id": "G1/G2 representation cost", "kind": "offline_exact", "finding": "Property reordering has zero token effect, so any benefit must come from quality, which is untested",
         "evidence": ox["OX04"]["delta_vs_baseline"]},
    ]
    with open(ev / "negative_results.jsonl", "w") as f:
        for r in neg:
            f.write(json.dumps(r) + "\n")
    # ---------------- discoveries (offline / descriptive only)
    tax = json.load(open(ev / "taxonomy_dedup.json"))
    disc = {"schema": "baton.intelligence_lab.discoveries/1",
            "classification_note": "None of these is an intelligence improvement. They are exact offline measurements or historical-evidence findings.",
            "discoveries": [
                {"id": "D1", "hypothesis": "O01/O11", "type": "historical (descriptive)", "claim": "Content serialized inside a JSON string argument is the dominant failure surface for Qwen2.5-7B: double-escaped code and Python-literal JSON artifacts account for about half of historical failures",
                 "evidence": {"double_escaped_code": 422, "python_literal_json_artifacts": "47 (q2_sequential) + 12 (13.6 l01-l03, 4 arms)", "historical_failures_dedup": sum(v for k, v in tax.get("classes", {}).items() if k != "success") if isinstance(tax.get("classes"), dict) else None},
                 "causal_status": "untested; G6b/O02/M14a are the decisive live tests"},
                {"id": "D2", "hypothesis": "M14a", "type": "counterfactual (offline)", "claim": "12 of 18 fresh non-JSON artifacts were the correct value written as a Python literal",
                 "evidence": {"non_json": ox["OX07"]["non_json_trajectories"], "would_pass": ox["OX07"]["semantically_correct_but_unserialized"]}},
                {"id": "D3", "hypothesis": "O09", "type": "exact measurement", "claim": "Qwen2.5 template + tokenizer (with 22 added tokens) reproduce vLLM prompt usage exactly",
                 "evidence": ox["OX01"]["captured_calls"]},
                {"id": "D4", "hypothesis": "O04", "type": "exact measurement", "claim": "Observation masking and prefix caching conflict: masking cut prompt tokens 1.4% but raised uncached tokens 18.4% (keep 2)",
                 "evidence": ox["OX12"]["direct_episode_totals"]},
                {"id": "D5", "hypothesis": "O06/T7a", "type": "exact measurement", "claim": "With real Composio schemas, at most ~84 tools fit Qwen2.5-7B's 32K window (104 after removing title/examples); subsetting is a feasibility requirement beyond that",
                 "evidence": ox["OX11"]["max_tools_in_32k_context"]},
                {"id": "D6", "hypothesis": "G4b/O17", "type": "exact measurement", "claim": "title/examples annotations are 16% of Composio schema tokens", "evidence": ox["OX11"]["saving_pct_all_tools"]},
                {"id": "D7", "hypothesis": "G2a/O12", "type": "exact measurement (upper bound)", "claim": "Per-request tool-order instability would cut block-reusable prefix from 67.7% to 7.5% of prompt tokens",
                 "evidence": ox["OX05"]["aggregate"]},
                {"id": "D8", "hypothesis": "E1a/O10", "type": "offline economics", "claim": "A one-shot completion continuation pays for itself in tokens per verified success if it rescues >= ~13% of triggered episodes",
                 "evidence": {k: v["breakeven_rescue_fraction"] for k, v in ox["OX08"]["economics_by_arm"].items()}},
                {"id": "D9", "hypothesis": "harness", "type": "defect", "claim": "The shared sandbox runs python -I, which ignores PYTHONDONTWRITEBYTECODE; stale __pycache__ can make a correct same-size fix fail verification",
                 "evidence": "S_cf01 reference failed until bytecode was purged; lab executor purges before run_python and verification"},
                {"id": "D10", "hypothesis": "P1a", "type": "reliability fix (reproduced)", "claim": "Default stale-connection replay could execute one inference twice; fixed by making replay opt-in (commit 9846f62)",
                 "evidence": "TestLabReplayCanDuplicateExecution: default 1 execution, opt-in replay 2"},
            ]}
    (ev / "research_discoveries.json").write_text(json.dumps(disc, indent=1))
    # ---------------- pareto frontier (computational axis only)
    pts = [{"mechanism": "full catalog (n tools)", "catalog_size": r["catalog_size"], "episode_prompt_tokens": r["episode_prompt_tokens_full"], "verified_success": None} for r in ox["OX03"]["rows"]]
    pts += [{"mechanism": "oracle subset", "catalog_size": r["catalog_size"], "episode_prompt_tokens": r["episode_oracle"], "verified_success": None} for r in ox["OX03"]["rows"]]
    pts += [{"mechanism": "deferred discovery", "catalog_size": r["catalog_size"], "episode_prompt_tokens": r["episode_deferred_estimate"], "verified_success": None} for r in ox["OX03"]["rows"]]
    (ev / "pareto_frontier.json").write_text(json.dumps({"schema": "baton.intelligence_lab.pareto/1", "status": "PENDING_LIVE",
                                                          "note": "Only the cost axis is measured. The quality axis (verified success) needs Stage B-D; no frontier point is claimed.",
                                                          "cost_points": pts}, indent=1))
    for name in LIVE_ONLY:
        p = ev / name
        if not p.exists() or p.stat().st_size == 0:
            p.write_text("")
    print("ok", len(exps), "experiments;", len(neg), "negative;", len(disc["discoveries"]), "discoveries")


if __name__ == "__main__":
    main(sys.argv[1])
