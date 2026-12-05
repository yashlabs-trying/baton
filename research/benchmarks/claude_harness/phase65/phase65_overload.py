#!/usr/bin/env python3
"""Q8: open-loop overload for direct mock, Baton, and LiteLLM."""
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import phase65_common as C  # noqa: E402

OUT = C.ROOT / "results/phase65/overload"
RATES = [200, 600, 1200, 2400]


def main():
    tag = sys.argv[1] if len(sys.argv) > 1 else "baseline"
    arms = sys.argv[2].split(",") if len(sys.argv) > 2 else ["mock", "baton", "litellm_B"]
    OUT.mkdir(parents=True, exist_ok=True)
    mock = C.start_mock()
    proc = None
    try:
        for arm in arms:
            if arm == "baton":
                proc, _ = C.start_baton("okslow", tag=tag)
            elif arm == "litellm_B":
                proc = C.start_litellm("litellm_B_minimal.yaml")
            try:
                for rate in RATES:
                    C.reset_mock()
                    url = "http://127.0.0.1:9000/m/okslow/v1/chat/completions" if arm == "mock" else (
                        "http://127.0.0.1:8100/v1/chat/completions" if arm == "baton" else
                        "http://127.0.0.1:4000/v1/chat/completions")
                    res = C.loadgen(url, ["-model", "okslow", "-rate", str(rate), "-d", "20s", "-timeout", "30s"], timeout=90)
                    rec = {"tag": tag, "arm": arm, "offered_rate": rate, "result": res,
                           "goodput": res.get("ok_rps"), "status": res.get("status"), "errors": res.get("errors")}
                    (OUT / ("%s_%s_%d.json" % (tag, arm, rate))).write_text(json.dumps(rec, indent=1), encoding="utf-8")
                    lat = res.get("lat_ms") or {}
                    print("%-10s %-10s offered=%-5d ok=%s/%s goodput=%.1f p50=%.1f p99=%.1f status=%s errs=%s" % (
                        tag, arm, rate, res.get("ok"), res.get("requests"), res.get("ok_rps", 0),
                        lat.get("p50", -1), lat.get("p99", -1), res.get("status"), res.get("errors")), flush=True)
            finally:
                if proc is not None:
                    C.stop(proc)
                    proc = None
    finally:
        C.stop(proc)
        C.stop(mock)


if __name__ == "__main__":
    main()
