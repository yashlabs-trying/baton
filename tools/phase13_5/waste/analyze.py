#!/usr/bin/env python3
"""Inference-waste analysis of recorded GPU agent traces (Phase 12 evidence).

Counts only what the traces contain: per-task turns, physical model calls,
prompt/completion tokens, verified success, and the share of prompt tokens a
turn re-sends from the previous turn's prompt (an upper bound on what prefix
caching could reuse; actual reuse was not recorded: usage_sources say
"unknown"). Failed-trajectory tokens are counted as spent without useful
work; whether a failure was preventable is not inferred.

usage: analyze.py <evidence dir> <out.json>
"""
import json
import os
import sys


def main(d, out):
    res = {}
    for cond in "ADEF":
        rows = [json.loads(l) for l in open(os.path.join(d, f"gpu_{cond}.jsonl"))]
        tot = {"tasks": len(rows), "successes": 0, "turns": 0, "model_calls": 0, "prompt_tokens": 0, "completion_tokens": 0,
               "failed_trajectory_tokens": 0, "failed_trajectory_calls": 0, "resent_prompt_tokens_upper_bound": 0,
               "single_turn_tasks": 0, "usage_sources": {}, "failure_reasons": {}}
        for r in rows:
            u = r.get("usage") or {}
            p, c = u.get("prompt_tokens", 0), u.get("completion_tokens", 0)
            turns = r.get("turns", 0)
            tot["turns"] += turns
            tot["model_calls"] += turns
            tot["prompt_tokens"] += p
            tot["completion_tokens"] += c
            for s in r.get("usage_sources") or []:
                tot["usage_sources"][s] = tot["usage_sources"].get(s, 0) + 1
            if r.get("success"):
                tot["successes"] += 1
            else:
                tot["failed_trajectory_tokens"] += p + c
                tot["failed_trajectory_calls"] += turns
                reason = (r.get("reason") or "unknown").split(":")[0][:60]
                tot["failure_reasons"][reason] = tot["failure_reasons"].get(reason, 0) + 1
            if turns <= 1:
                tot["single_turn_tasks"] += 1
            # A turn's prompt contains the previous turn's prompt plus its output
            # and the tool result; with only per-task totals recorded, the
            # re-sent share is bounded by prompt_tokens * (turns-1)/turns.
            if turns > 1:
                tot["resent_prompt_tokens_upper_bound"] += int(p * (turns - 1) / turns)
        t = tot["prompt_tokens"] + tot["completion_tokens"]
        s = tot["successes"]
        tot["total_tokens"] = t
        tot["tokens_per_verified_success"] = round(t / s, 1) if s else None
        tot["calls_per_verified_success"] = round(tot["model_calls"] / s, 2) if s else None
        tot["verified_successes_per_million_tokens"] = round(s / t * 1e6, 1) if t else None
        tot["verified_successes_per_100_calls"] = round(100 * s / tot["model_calls"], 1) if tot["model_calls"] else None
        tot["failed_trajectory_token_share"] = round(tot["failed_trajectory_tokens"] / t, 3) if t else None
        res[cond] = tot
    res["_note"] = ("Phase 12 conditions (reports/phase12-ultimate5h/26): A Baton with MASI off, F Baton with MASI on, "
                    "D direct inference with the original schema, E direct inference with the transformed schema. "
                    "16 historical (development) tasks each, one model and runtime, greedy decoding. Recorded in Phase 12, "
                    "not re-run. Fresh tasks: D 7/16, E 8/16 (not significant).")
    json.dump(res, open(out, "w"), indent=1)
    for k in "ADEF":
        r = res[k]
        print(k, {x: r[x] for x in ("successes", "model_calls", "total_tokens", "tokens_per_verified_success", "calls_per_verified_success", "failed_trajectory_token_share", "resent_prompt_tokens_upper_bound")})


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
