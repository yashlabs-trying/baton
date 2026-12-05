"""Retry amplification: upstream attempts per *logical* client request.

For each gateway arm and each failure model, issue N logical requests through the
official openai Python SDK (as most agent frameworks do), first with max_retries=0
(gateway-only behaviour) and then with the SDK default (max_retries=2), and count the
attempts that reached the mock backend. Also records wall time per logical request.
"""
import argparse, json, time, urllib.request
import openai

MOCK = "http://127.0.0.1:9000"


def reset():
    urllib.request.urlopen(urllib.request.Request(MOCK + "/reset", method="POST")).read()


def stats():
    return json.loads(urllib.request.urlopen(MOCK + "/stats").read())


ap = argparse.ArgumentParser()
ap.add_argument("--port", type=int, required=True)
ap.add_argument("--arm", required=True)
ap.add_argument("--n", type=int, default=5)
ap.add_argument("--models", default="dead,dead429,e503,e429,rst,flaky2")
ap.add_argument("--out", required=True)
a = ap.parse_args()
rows = []
for sdk_retries in (0, 2):
    cli = openai.OpenAI(base_url=f"http://127.0.0.1:{a.port}/v1", api_key="sk-bench-1234",
                        max_retries=sdk_retries, timeout=120)
    for model in a.models.split(","):
        reset()
        outcomes, t0 = {}, time.time()
        for i in range(a.n):
            try:
                cli.chat.completions.create(model=model, messages=[{"role": "user", "content": f"q{i}"}],
                                            extra_headers={"X-Req-Key": f"{a.arm}-{sdk_retries}-{model}-{i}"})
                k = "ok"
            except Exception as e:  # noqa: BLE001
                k = type(e).__name__
            outcomes[k] = outcomes.get(k, 0) + 1
        s = stats()
        rows.append({"arm": a.arm, "sdk_max_retries": sdk_retries, "model": model, "logical_requests": a.n,
                     "upstream_attempts": sum(s["attempts"].values()), "attempts_by_mode": s["attempts"],
                     "attempts_per_logical": sum(s["attempts"].values()) / a.n,
                     "wall_s_per_logical": (time.time() - t0) / a.n, "outcomes": outcomes})
        print(json.dumps(rows[-1]), flush=True)
json.dump(rows, open(a.out, "w"), indent=1)
