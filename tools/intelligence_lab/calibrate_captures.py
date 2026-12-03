"""Exact per-call calibration: re-render captured upstream requests (Phase 12 GPU
captures hold the full request and response bodies) with the Qwen2.5 template +
tokenizer and compare with vLLM's usage.prompt_tokens."""
import base64, json, sys, os, glob
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import qwen_tokens as q

def main(cap_glob, out):
    rows = []
    for f in sorted(glob.glob(cap_glob)):
        for line in open(f, encoding="utf-8-sig"):
            c = json.loads(line)
            if not c.get("response_b64"):
                continue
            req = json.loads(base64.b64decode(c["request_b64"]))
            try:
                resp = json.loads(base64.b64decode(c["response_b64"]))
            except Exception:
                continue
            u = (resp.get("usage") or {}).get("prompt_tokens")
            if u is None:
                continue
            n = q.prompt_tokens(req["messages"], req.get("tools"))
            rows.append({"capture": os.path.basename(f), "label": c.get("label"), "recorded": u, "reconstructed": n,
                         "delta": n - u, "n_messages": len(req["messages"]), "n_tools": len(req.get("tools") or [])})
    exact = sum(r["delta"] == 0 for r in rows)
    summ = {"calls": len(rows), "exact": exact, "max_abs_delta": max((abs(r["delta"]) for r in rows), default=None),
            "multi_turn_calls": sum(r["n_messages"] > 2 for r in rows),
            "multi_turn_exact": sum(r["n_messages"] > 2 and r["delta"] == 0 for r in rows)}
    json.dump({"summary": summ, "rows": rows}, open(out, "w"), indent=1)
    print(summ)
    for r in rows:
        if r["delta"]:
            print(r)

if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
