#!/usr/bin/env python3
"""Q1: functional and streaming-integrity matrix for direct, goref, Baton, LiteLLM."""
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import phase65_common as C  # noqa: E402

MODES = ["ok", "tool", "ptool", "ptool_noindex", "ptool_interleave", "badargs",
         "notdone", "midrst", "e429", "e500", "e503", "rst"]
OUT = C.ROOT / "results/phase65"


def row(arm, mode, stream, res, stats):
    lat = res.get("lat_ms") or {}
    ttft = res.get("ttft_ms") or {}
    return {
        "arm": arm, "mode": mode, "stream": stream,
        "requests": res.get("requests"), "ok": res.get("ok"),
        "status": res.get("status"), "errors": res.get("errors"),
        "finish": res.get("finish"), "saw_done": res.get("saw_done"),
        "tool": res.get("tool"), "lat_p50": lat.get("p50"), "ttft_p50": ttft.get("p50"),
        "upstream_attempts": sum((stats.get("attempts") or {}).values()),
        "upstream_attempts_by_mode": stats.get("attempts"),
    }


def main():
    arm_filter = sys.argv[1].split(",") if len(sys.argv) > 1 and sys.argv[1] else None
    mode_filter = sys.argv[2].split(",") if len(sys.argv) > 2 and sys.argv[2] else MODES
    suffix = sys.argv[3] if len(sys.argv) > 3 else "matrix"
    Out = OUT / "functional"
    Out.mkdir(parents=True, exist_ok=True)
    mock = C.start_mock()
    goref = None
    litellm = None
    rows = []
    try:
        goref = C.start_goref()
        try:
            litellm = C.start_litellm("litellm_B_minimal.yaml")
        except Exception as exc:  # noqa: BLE001
            print("LITELLM_START_FAILED", exc)
            litellm = None
        for arm in (arm_filter or ["mock", "goref", "baton_baseline", "litellm_B"]):
            if arm == "litellm_B" and litellm is None:
                continue
            for mode in mode_filter:
                baton = None
                try:
                    if arm == "mock":
                        url = C.MOCK + "/m/%s/v1/chat/completions" % mode
                    elif arm == "goref":
                        url = "http://127.0.0.1:4100/v1/chat/completions"
                    elif arm == "litellm_B":
                        url = "http://127.0.0.1:4000/v1/chat/completions"
                    else:
                        baton, _ = C.start_baton(mode)
                        url = "http://127.0.0.1:8100/v1/chat/completions"
                    for stream in (False, True):
                        C.reset_mock()
                        args = ["-model", mode, "-tools", "-n", "2", "-timeout", "30s"]
                        if stream:
                            args.append("-stream")
                        res = C.loadgen(url, args)
                        stats = C.mock_stats()
                        rows.append(row(arm, mode, stream, res, stats))
                        print(arm, mode, stream, res.get("status"), res.get("errors"),
                              res.get("tool"), "att=%s" % sum(stats.get("attempts", {}).values()),
                              flush=True)
                finally:
                    if baton is not None:
                        C.stop(baton)
        (Out / ("functional_matrix_" + suffix + ".jsonl")).write_text(
            "\n".join(json.dumps(r) for r in rows) + "\n", encoding="utf-8")
        print("wrote", Out / ("functional_matrix_" + suffix + ".jsonl"))
    finally:
        C.stop(litellm)
        C.stop(goref)
        C.stop(mock)


if __name__ == "__main__":
    main()

