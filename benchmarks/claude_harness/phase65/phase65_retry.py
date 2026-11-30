#!/usr/bin/env python3
"""Q6: upstream attempts per logical request through the official OpenAI SDK."""
import json
import sys
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import phase65_common as C  # noqa: E402

try:
    import openai
except ImportError:
    print("SKIP: openai SDK not importable; run with venv-litellm/bin/python")
    raise SystemExit(0)

OUT = C.ROOT / "results/phase65/retry"


def main():
    tag = sys.argv[1] if len(sys.argv) > 1 else "baseline"
    n = int(sys.argv[2]) if len(sys.argv) > 2 else 4
    arms = sys.argv[3].split(",") if len(sys.argv) > 3 else ["goref", "baton", "litellm_B", "litellm_C"]
    OUT.mkdir(parents=True, exist_ok=True)
    mock = C.start_mock()
    rows = []
    try:
        for arm in arms:
            modes = ["dead", "dead429", "flaky2"] if arm != "litellm_C" else ["dead", "dead429"]
            port = 4000 if arm.startswith("litellm") else 8100 if arm == "baton" else 4100
            for sdk_retries in (0, 2):
                for mode in modes:
                    proc = None
                    try:
                        if arm == "goref":
                            proc = C.start_goref()
                        elif arm == "baton":
                            proc, _ = C.start_baton(mode, tag=tag)
                        else:
                            cfg = "litellm_B_minimal.yaml" if arm == "litellm_B" else "litellm_C_resilience.yaml"
                            proc = C.start_litellm(cfg)
                        C.reset_mock()
                        client = openai.OpenAI(base_url="http://127.0.0.1:%d/v1" % port,
                                               api_key="sk-bench-1234", max_retries=sdk_retries, timeout=120)
                        outcomes = {}
                        t0 = time.time()
                        for i in range(n):
                            try:
                                client.chat.completions.create(
                                    model=mode,
                                    messages=[{"role": "user", "content": "q"}],
                                    extra_headers={"X-Req-Key": "%s-%s-%d-%d" % (arm, mode, sdk_retries, i)})
                                k = "ok"
                            except Exception as exc:  # noqa: BLE001
                                k = type(exc).__name__
                            outcomes[k] = outcomes.get(k, 0) + 1
                        stats = C.mock_stats()
                        attempts = sum((stats.get("attempts") or {}).values())
                        row = {"tag": tag, "arm": arm, "mode": mode, "sdk_max_retries": sdk_retries,
                               "logical_requests": n, "upstream_attempts": attempts,
                               "attempts_per_logical": attempts / n,
                               "wall_s_per_logical": (time.time() - t0) / n,
                               "outcomes": outcomes, "attempts_by_mode": stats.get("attempts")}
                        rows.append(row)
                        print("%-10s %-8s sdk=%d attempts/logical=%.2f wall=%.2fs outcomes=%s" % (
                            arm, mode, sdk_retries, row["attempts_per_logical"], row["wall_s_per_logical"], outcomes),
                              flush=True)
                    finally:
                        if proc is not None:
                            C.stop(proc)
        (OUT / ("retry_%s.json" % tag)).write_text(json.dumps(rows, indent=1), encoding="utf-8")
    finally:
        C.stop(mock)


if __name__ == "__main__":
    main()
