#!/usr/bin/env python3
"""Context and tool-catalog measurements on the Phase 13.6 fresh block.

Per trajectory (from recorded events; tool outputs are the runner's stored
copies, truncated at 1,000 characters, so re-sent observation volume is a
lower bound):
  - observation characters re-sent in later turns (what observation masking
    of all but the latest k observations would remove),
  - tool-schema characters re-sent per call and the share belonging to tools
    the trajectory never called (catalog pruning upper bound),
  - required-tool recall of a hypothetical catalog limited to tools that
    successful arms used for the same task (measures how often pruning by
    observed use would have removed a tool another arm needed).
No model is called. Characters are reported; tokens are estimated at 4
characters per token only where labelled.
usage: analyze.py <13.6 evidence dir> <frozen_task_manifest.json> <out.jsonl>
"""
import json, os, sys

ARMS = ["direct", "litellm", "baton_off", "baton_masi"]


def main(ev, manifest, outp):
    m = json.load(open(manifest))
    base_tools = m.get("tools") or []
    tasks = {t["id"]: t for t in m["tasks"] if t.get("execution_block")}
    R = {a: {json.loads(l)["task_id"]: json.loads(l) for l in open(os.path.join(ev, "agent_%s.jsonl" % a))} for a in ARMS}
    rows = []
    for tid, t in sorted(tasks.items()):
        tools = t.get("tools") or base_tools
        schema_chars = {x["function"]["name"]: len(json.dumps(x)) for x in tools}
        used_by_success = set()
        for a in ARMS:
            if R[a][tid]["success"]:
                used_by_success |= {e["tool"] for e in R[a][tid]["events"]}
        for a in ARMS:
            r = R[a][tid]
            turns = sorted({e["turn"] for e in r["events"]})
            obs_by_turn = {}
            for e in r["events"]:
                obs_by_turn.setdefault(e["turn"], 0)
                obs_by_turn[e["turn"]] += len(e["output"])
            calls = r["turns"]
            resent = {1: 0, 2: 0, "all": 0}
            for i, tt in enumerate(turns):
                later_calls = calls - (i + 1)  # model calls after this observation was added
                for k in (1, 2):
                    # masking keeps the latest k observations: this one is re-sent
                    # in full for its next k calls, then replaced by a stub
                    resent[k] += obs_by_turn[tt] * max(0, later_calls - k)
                resent["all"] += obs_by_turn[tt] * max(0, later_calls)
            used = {e["tool"] for e in r["events"]}
            unused_chars = sum(c for n, c in schema_chars.items() if n not in used)
            rows.append({
                "task_id": tid, "arm": a, "success": r["success"], "model_calls": calls,
                "prompt_tokens": r["usage"]["prompt_tokens"],
                "observation_chars_resent_total": resent["all"],
                "masking_k1_chars_removed": resent[1], "masking_k2_chars_removed": resent[2],
                "masking_k1_tokens_removed_est": round(resent[1] / 4),
                "tool_schema_chars_per_call": sum(schema_chars.values()),
                "unused_tool_schema_chars_per_call": unused_chars,
                "tools_offered": len(schema_chars), "tools_used": sorted(used),
                "pruned_catalog_recall": (len(used & used_by_success) / len(used)) if used and used_by_success else None,
            })
    with open(outp, "w") as f:
        for r in rows:
            f.write(json.dumps(r, sort_keys=True) + "\n")
    for a in ARMS:
        rs = [r for r in rows if r["arm"] == a]
        pt = sum(r["prompt_tokens"] for r in rs)
        k1 = sum(r["masking_k1_tokens_removed_est"] for r in rs)
        sch = sum(r["tool_schema_chars_per_call"] * r["model_calls"] for r in rs) / 4
        un = sum(r["unused_tool_schema_chars_per_call"] * r["model_calls"] for r in rs) / 4
        rec = [r["pruned_catalog_recall"] for r in rs if r["pruned_catalog_recall"] is not None]
        print(a, "prompt_tokens", pt, "masking_k1_est_tokens", k1, "(%.1f%%)" % (100 * k1 / pt), "schema_tokens_est", round(sch),
              "(%.1f%%)" % (100 * sch / pt), "unused_schema_tokens_est", round(un), "(%.1f%%)" % (100 * un / pt),
              "recall<1:", sum(1 for x in rec if x < 1), "of", len(rec))


if __name__ == "__main__":
    main(*sys.argv[1:4])
