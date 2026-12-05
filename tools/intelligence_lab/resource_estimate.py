"""Smallest decisive live campaign: calls, tokens, GPU hours and AICredits estimate.

Token figures: exact first-call prompt tokens of every development task (Qwen2.5 tokenizer;
hosted tokenizers differ, so hosted token counts carry +-20%), plus per-call growth and
calls/episode measured on Phase 13.6 Direct trajectories. Prices: AICredits catalog snapshot
from Phase 12 (must be re-queried before spending; not a current quote).
GPU time: Phase 13.6 Direct mean wall time per episode on the RTX 2000 Ada (16 GB) scaled by
prompt tokens, sequential execution (pairing discipline), plus a fixed setup allowance.

usage: resource_estimate.py EVIDENCE_DIR
"""
import json
import statistics as st
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path.insert(0, str(HERE))
import qwen_tokens as q  # noqa: E402

SYS = ("You are a careful problem-solving agent. Use tools to inspect and change the workspace. "
       "Verification is external; do not merely claim success.")

# Stage B conditions: (label, intervention spec, families it applies to)
FAM_ALL = ["ja", "lr", "dp", "tc", "er", "cf", "lc"]
JSONF = ["ja", "lr", "dp", "tc", "er", "lc"]
STAGE_B = [
    ("A_direct", [], FAM_ALL, 3),
    ("B_litellm", [], FAM_ALL, 1),
    ("C_baton_transparent", [], FAM_ALL, 1),
    ("E_baton_masi_recover", [], FAM_ALL, 3),
    ("D+python_literal_json", ["python_literal_json"], JSONF, 3),
    ("D+json_reminder", ["json_reminder"], JSONF, 3),
    ("D+typed_json_tool", ["typed_json_tool"], JSONF, 3),
    ("D+completion_contract", ["completion_contract"], JSONF + ["cf"], 3),
    ("D+actionable_errors", ["actionable_errors"], ["er", "dp", "ja", "cf"], 3),
    ("D+strip_root_ap_false", ["strip_root_ap_false"], FAM_ALL, 3),
    ("D+required_first", ["required_first"], FAM_ALL, 2),
    ("D+compact_schemas", ["compact_schemas"], ["lc"], 3),
    ("D+lexical_prune_k8", [{"name": "lexical_prune", "k": 8}], ["lc"], 3),
    ("D+lexical_prune_k8_restore", [{"name": "lexical_prune", "k": 8, "restore": True}], ["lc"], 3),
    ("D+oracle_subset", ["oracle_subset"], ["lc"], 3),
    ("D+observation_mask_2", [{"name": "observation_mask", "keep": 2}], ["lr", "cf"], 3),
]
STAGE_C_SURVIVORS = 8          # replicate up to 8 survivors on R (all families they apply to), 3 repeats
STAGE_D_FINALISTS = 4          # 3-5 finalists on the sealed holdout, 3 repeats, plus baseline
HOSTED = {  # cross-model generalization of finalists only (spec: do not spread budget)
    "google/gemini-3.1-flash-lite": "Gemini family; used in Phase 13.6 hosted runs",
    "qwen/qwen3-30b-a3b-instruct-2507": "additional capable Qwen variant",
}
HOSTED_OPTIONAL = {"mistralai/ministral-8b-2512": "Mistral family", "deepseek/deepseek-v3.2": "DeepSeek family"}


def calls_and_growth():
    sys.path.insert(0, str(HERE))
    import offline_experiments as ox
    calls, growth, compl = [], [], []
    for r in ox.trajectories("direct"):
        if r["errors"]:
            continue
        ps = ox.rebuild(r, ox.TASKS[r["task_id"]]["tools"] or ox.TOOLS)
        calls.append(len(ps))
        growth += [len(ps[i]) - len(ps[i - 1]) for i in range(1, len(ps))]
        compl.append(r["usage"]["completion_tokens"] / max(len(ps), 1))
    wall = [r["wall_ms"] for r in ox.trajectories("direct") if not r["errors"]]
    ptok = [r["usage"]["prompt_tokens"] for r in ox.trajectories("direct") if not r["errors"]]
    return st.mean(calls), st.mean(growth), st.mean(compl), st.mean(wall) / 1000.0, st.mean(ptok)


def main(ev_dir):
    ev = Path(ev_dir)
    dev = json.load(open(ev / "development_partition.json"))
    commit = json.load(open(ev / "sealed_holdout_commitment.json"))
    calls, growth, compl, wall_s, ptok_hist = calls_and_growth()
    first = {}
    for t in dev["screening"] + dev["replication"]:
        msgs = [{"role": "system", "content": SYS}, {"role": "user", "content": t["instruction"]}]
        first.setdefault(t["family"], []).append(q.prompt_tokens(msgs, t["tools"] or None if t["tools"] else _core()))
    fam_first = {f: st.mean(v) for f, v in first.items()}
    fam_files = {}
    for t in dev["screening"] + dev["replication"]:
        fam_files.setdefault(t["family"], []).append(sum(q.count(c) for c in t["initial_files"].values()))
    fam_files = {f: st.mean(v) for f, v in fam_files.items()}

    def episode_tokens(f):
        # file contents read on call 1 stay in context for the remaining calls (logs truncate them, so add explicitly)
        p = sum(fam_first[f] + growth * k + (fam_files[f] if k else 0) for k in range(round(calls)))
        return p, compl * round(calls)

    def episode_wall(f):
        p, _ = episode_tokens(f)
        return wall_s * (0.5 + 0.5 * p / ptok_hist)  # half fixed (decode, tools), half prefill-proportional
    per_fam_S = {f: sum(1 for t in dev["screening"] if t["family"] == f) for f in FAM_ALL}
    stages = {}
    b = {"episodes": 0, "calls": 0, "prompt_tokens": 0, "completion_tokens": 0, "gpu_seconds": 0.0}
    for label, ivs, fams, reps in STAGE_B:
        for f in fams:
            n = per_fam_S[f] * reps
            p, c = episode_tokens(f)
            extra = 1 if "completion_contract" in json.dumps(ivs) else 0
            b["episodes"] += n
            b["calls"] += n * (round(calls) + extra * 0.25)
            b["prompt_tokens"] += n * p
            b["completion_tokens"] += n * c
            b["gpu_seconds"] += n * episode_wall(f)
    stages["B_screening_qwen_local"] = b
    avg_ep = {k: b[k] / b["episodes"] for k in ("calls", "prompt_tokens", "completion_tokens", "gpu_seconds")}
    c_eps = STAGE_C_SURVIVORS * 20 * 3 + 28 * 3
    d_eps = (STAGE_D_FINALISTS + 1) * commit["task_count"] * 3
    e_eps = 2 * 28 * 3
    for name, eps in (("C_replication_qwen_local", c_eps), ("D_sealed_holdout_qwen_local", d_eps), ("E_combined_qwen_local", e_eps)):
        stages[name] = {"episodes": eps, **{k: eps * v for k, v in avg_ep.items()}}
    local = {k: sum(s[k] for s in stages.values()) for k in ("episodes", "calls", "prompt_tokens", "completion_tokens", "gpu_seconds")}
    snap = {m["id"]: m for m in json.load(open(ROOT / "reports/phase12-ultimate5h/evidence/model_catalog_snapshot.json", encoding="utf-8-sig"))["data"]}
    hosted_eps = (STAGE_D_FINALISTS + 1) * (28 + commit["task_count"])  # R + H, 1 repeat per hosted model
    hosted = {}
    for m, why in {**HOSTED, **HOSTED_OPTIONAL}.items():
        s = snap.get(m)
        p = hosted_eps * avg_ep["prompt_tokens"] * 1.2  # +20% tokenizer uncertainty
        c = hosted_eps * avg_ep["completion_tokens"] * 1.5  # hosted models write more prose
        cost = p * s["input_cost_per_token_inr"] + c * s["output_cost_per_token_inr"] if s else None
        hosted[m] = {"why": why, "in_catalog_snapshot": bool(s), "episodes": hosted_eps, "calls": round(hosted_eps * avg_ep["calls"]),
                     "prompt_tokens": round(p), "completion_tokens": round(c), "inr_estimate_uncached": round(cost, 2) if cost else None,
                     "optional": m in HOSTED_OPTIONAL}
    core_inr = sum(v["inr_estimate_uncached"] for v in hosted.values() if not v["optional"])
    all_inr = sum(v["inr_estimate_uncached"] for v in hosted.values())
    gpu_h = local["gpu_seconds"] / 3600 + 1.5  # +1.5 h setup, model load, warm-up, smoke tests
    out = {"schema": "baton.intelligence_lab.resource_estimate/1",
           "assumptions": {"calls_per_episode": round(calls, 2), "prompt_growth_per_call": round(growth, 1),
                           "completion_tokens_per_call": round(compl, 1), "direct_wall_seconds_per_episode_13_6": round(wall_s, 2),
                           "first_call_prompt_tokens_by_family": {k: round(v) for k, v in fam_first.items()},
                           "initial_file_tokens_by_family": {k: round(v) for k, v in fam_files.items()},
                           "price_source": "AICredits catalog snapshot (Phase 12), INR; re-query before spending",
                           "hosted_tokens": "+20% prompt, +50% completion vs Qwen measurements"},
           "gpu": {"required": "1x NVIDIA GPU with >=16 GB (RTX 2000 Ada 16 GB used in Phases 12-13.6) or 24 GB (L4/A10/RTX 4090) for headroom; Bubblewrap-capable host or separate sandbox host",
                   "runtime": "vLLM 0.10.2, Qwen/Qwen2.5-7B-Instruct-AWQ, hermes parser, prefix caching on, batch-invariant mode if available",
                   "estimated_hours": round(gpu_h, 1), "sequential_execution": True},
           "local_stages": {k: {kk: round(vv) for kk, vv in v.items()} for k, v in stages.items()}, "local_total": {k: round(v) for k, v in local.items()},
           "hosted_models": hosted, "aicredits_inr_core": round(core_inr, 2), "aicredits_inr_with_optional": round(all_inr, 2),
           "aicredits_inr_request_with_margin": round(max(core_inr * 1.5, core_inr + 50), 2),
           "composio": {"required_connections": 0, "reason": "tool-catalog experiments use the recorded 1,000 Composio schemas; no execution needed",
                        "optional": "1 read-only GitHub connection for a real-tool replication of T4a on live schemas; no writes"},
           "planned_experiments": {"stage_b_conditions": len(STAGE_B), "stage_c_survivors": STAGE_C_SURVIVORS, "stage_d_finalists": STAGE_D_FINALISTS},
           "expected_matched_tasks": {"stage_b_paired_task_repeats": int(b["episodes"]), "stage_d_holdout_tasks": commit["task_count"],
                                      "stage_d_paired_units_per_finalist": commit["task_count"] * 3},
           "power_note": "With 126 paired units per finalist (42 tasks x 3), a discordant split of 20:6 gives exact McNemar p~0.009; a +5 pp effect is NOT reliably detectable at this size."}
    (ev / "resource_estimate.json").write_text(json.dumps(out, indent=1))
    print(json.dumps({k: out[k] for k in ("local_total", "aicredits_inr_core", "aicredits_inr_with_optional", "aicredits_inr_request_with_margin")}),
          out["gpu"]["estimated_hours"], {m: v["inr_estimate_uncached"] for m, v in hosted.items()})


def _core():
    sys.path.insert(0, str(ROOT / "research/benchmarks/phase13_7"))
    import runner
    return runner.TOOLS


if __name__ == "__main__":
    main(sys.argv[1])
