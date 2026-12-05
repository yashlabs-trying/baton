#!/usr/bin/env python3
"""Verify Phase B workspaces with the unmodified verifier.py + bubblewrap sandbox."""
import json, sys, glob, os
sys.path.insert(0, "/tmp/wt/tools/ascension/harness")
import sandbox
from verifier import verify
ok, detail = sandbox.preflight(); assert ok, detail
H = "/tmp/wt/tools/ascension/harness"
tasks = {t["id"]: t for f in ("realwork20.json", "fresh_controls10.json") for t in json.load(open(f"{H}/{f}"))["tasks"]}
ROOT = sys.argv[1]  # local copy of /workspace/fq/qual
out = open(sys.argv[2], "w")
for fn in sorted(glob.glob(f"{ROOT}/rep*.jsonl")):
    for line in open(fn):
        r = json.loads(line)
        ws = r["workspace"].replace("/workspace/fq/qual", ROOT)
        try:
            okv, reason, observed = verify(tasks[r["task_id"]], ws)
        except Exception as e:
            okv, reason, observed = False, f"verifier exception: {e}", {}
        r.update({"success": bool(okv), "reason": reason, "observed": observed, "verified_at": "container-bwrap"})
        out.write(json.dumps(r) + "\n")
print("done")
