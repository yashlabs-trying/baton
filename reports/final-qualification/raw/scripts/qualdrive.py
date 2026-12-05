#!/usr/bin/env python3
"""Phase B driver: frozen arms A-F (+ supplemental S2), Latin-square interleaving
per task, one repetition per invocation. Verification is deferred: each task
workspace is preserved and verified afterwards by the unmodified verifier.py
inside bubblewrap on a host that permits namespaces (the GPU pod does not).
No generated code is executed on the pod."""
import json, os, shutil, sys, time
sys.path.insert(0, "/workspace/fq/bin/harness")
import agent_runner as ar
from openai import OpenAI

REP = int(sys.argv[1]); OUT = sys.argv[2]; ONLY = sys.argv[3].split(",") if len(sys.argv) > 3 else None
V, L, B = "http://127.0.0.1:8000/v1", "http://127.0.0.1:4000/v1", "http://127.0.0.1:%d/v1"
ARMS = [  # frozen order (08 report §3) + supplemental S2
    ("A_direct", V, "none", {}, None),
    ("B_litellm", L, "local", {}, None),
    ("C_baton", B % 18002, "local", {}, None),
    ("D_baton_repair", B % 18003, "local", {}, None),
    ("E_direct_client_repair", V, "none", {}, "/workspace/fq/bin/escapereplay"),
    ("F_direct_sequential", V, "none", {"parallel_tool_calls": False}, None),
    ("S2_baton_sequential", B % 18002, "local", {"parallel_tool_calls": False}, None),
]
if ONLY: ARMS = [a for a in ARMS if a[0] in ONLY]
MODEL = "qwen2.5-7b-instruct-awq"
tasks = [("realwork20", t) for t in json.load(open("/workspace/fq/bin/harness/realwork20.json"))["tasks"]] + \
        [("fresh10", t) for t in json.load(open("/workspace/fq/bin/harness/fresh_controls10.json"))["tasks"]]
ar.verify = lambda task, ws: (False, "deferred_verification", {})
root = f"/workspace/fq/qual/rep{REP}/tmp"; os.makedirs(root, exist_ok=True)
wsroot = f"/workspace/fq/qual/rep{REP}/ws"
clients = {a[0]: OpenAI(base_url=a[1], api_key=a[2], max_retries=0, timeout=300) for a in ARMS}
n = len(ARMS)
with open(OUT, "a") as f:
    for i, (suite, task) in enumerate(tasks):
        k = (i + 3 * REP) % n
        order = ARMS[k:] + ARMS[:k]          # cyclic Latin square, shifted per repetition
        for pos, (arm, url, tok, extra, crep) in enumerate(order):
            ar.EXTRA.clear(); ar.EXTRA.update(extra); ar.CLIENT_REPAIR = crep
            t0 = time.time()
            row = ar.run_task(clients[arm], MODEL, task, root)
            dst = f"{wsroot}/{arm}/{task['id']}"
            if os.path.exists(dst): shutil.rmtree(dst)
            shutil.copytree(row["workspace"], dst); shutil.rmtree(row["workspace"], ignore_errors=True)
            row.update({"condition": arm, "rep": REP, "suite": suite, "order_pos": pos, "t_start": t0, "workspace": dst})
            f.write(json.dumps(row) + "\n"); f.flush()
            print(f"rep{REP} {i:02d} {task['id']:<28} {arm:<24} turns={row['turns']} calls={row['tool_calls']} "
                  f"err={len(row['errors'])} crep={len(row['client_repairs'])} grep={row['gateway_repairs']} {row['wall_ms']/1000:.1f}s", flush=True)
