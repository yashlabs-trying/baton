#!/usr/bin/env python3
"""Generate the benchmark charts in assets/benchmarks/ from committed evidence.

Standard library only. Every number is read from a raw evidence file under
reports/; nothing is typed in by hand. Run from the repository root:

    python3 benchmarks/charts/make_charts.py

Palette: categorical slots validated for light mode (CVD dE >= 12.6 adjacent);
the direct-vLLM baseline is neutral gray and dashed. Every chart carries
direct value labels (two slots are below 3:1 contrast, so labels are required)
and the same numbers appear as tables in docs/benchmarks/.
"""
import gzip
import json
import os
from xml.sax.saxutils import escape

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
OUT = os.path.join(ROOT, "assets", "benchmarks")
FQ = os.path.join(ROOT, "reports", "final-qualification", "raw")
ASC = os.path.join(ROOT, "reports", "ascension", "evidence")
RC = os.path.join(ROOT, "reports", "release-candidate", "raw")

INK, INK2, GRID, SURFACE = "#191919", "#666666", "#e6e6e6", "#ffffff"
COLOR = {"Baton": "#257de0", "Bifrost": "#f47230", "LiteLLM": "#00b894", "Direct vLLM": "#8a8a8a"}
FONT = "system-ui,-apple-system,'Segoe UI',Roboto,Helvetica,Arial,sans-serif"


def svg(w, h, title, desc, body):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}" role="img" '
            f'aria-labelledby="t d" font-family="{FONT}">\n<title id="t">{escape(title)}</title>\n'
            f'<desc id="d">{escape(desc)}</desc>\n'
            f'<rect width="{w}" height="{h}" rx="10" fill="{SURFACE}" stroke="{GRID}"/>\n{body}</svg>\n')


def text(x, y, s, size=13, color=INK, anchor="start", weight="normal"):
    return f'<text x="{x:.1f}" y="{y:.1f}" font-size="{size}" fill="{color}" text-anchor="{anchor}" font-weight="{weight}">{escape(s)}</text>\n'


def nice(v):
    """Smallest 4-step axis maximum (step 1/2/2.5/5 x 10^k) that covers v."""
    import math
    raw = v / 4
    mag = 10 ** math.floor(math.log10(raw))
    for m in (1, 2, 2.5, 5, 10):
        if m * mag >= raw:
            return 4 * m * mag
    return v


def hbar(name, title, subtitle, rows, unit, fmt, note, left=170, domain=None):
    """rows: [(label, value, color)] drawn top to bottom."""
    w, right, top, bh, gap = 760, 110, 78, 26, 14
    h = top + len(rows) * (bh + gap) + 54
    vmax = domain or nice(max(v for _, v, _ in rows) or 1)
    plot = w - left - right
    b = text(24, 34, title, 17, INK, weight="600") + text(24, 56, subtitle, 12.5, INK2)
    for i in range(5):
        x = left + plot * i / 4
        b += f'<line x1="{x:.1f}" y1="{top - 8}" x2="{x:.1f}" y2="{h - 44}" stroke="{GRID}" stroke-width="1"/>\n'
        b += text(x, h - 28, fmt(vmax * i / 4), 11, INK2, "middle")
    for i, (label, v, color) in enumerate(rows):
        y = top + i * (bh + gap)
        bw = max(2.0, plot * v / vmax)
        b += text(left - 12, y + bh / 2 + 4.5, label, 13, INK, "end")
        b += f'<rect x="{left}" y="{y}" width="{bw:.1f}" height="{bh}" rx="4" fill="{color}"/>\n'
        b += text(left + bw + 8, y + bh / 2 + 4.5, fmt(v) + " " + unit, 12.5, INK, weight="600")
    b += text(24, h - 10, note, 11, INK2)
    desc = "; ".join(f"{l}: {fmt(v)} {unit}" for l, v, _ in rows)
    open(os.path.join(OUT, name), "w").write(svg(w, h, title, desc, b))


def lines(name, title, subtitle, xs, series, unit, note):
    """series: [(label, [y...], color, dashed)]"""
    w, h, left, right, top, bottom = 760, 396, 70, 120, 96, 70
    plot_w, plot_h = w - left - right, h - top - bottom
    ymax = max(max(v) for _, v, _, _ in series)
    ymax = (int(ymax / 100) + 1) * 100
    X = lambda i: left + plot_w * i / (len(xs) - 1)
    Y = lambda v: top + plot_h * (1 - v / ymax)
    b = text(24, 34, title, 17, INK, weight="600") + text(24, 56, subtitle, 12.5, INK2)
    for k in range(6):
        v = ymax * k / 5
        b += f'<line x1="{left}" y1="{Y(v):.1f}" x2="{left + plot_w}" y2="{Y(v):.1f}" stroke="{GRID}" stroke-width="1"/>\n'
        b += text(left - 8, Y(v) + 4, f"{v:.0f}", 11, INK2, "end")
    for i, x in enumerate(xs):
        b += text(X(i), top + plot_h + 20, str(x), 11.5, INK2, "middle")
    b += text(left + plot_w / 2, top + plot_h + 40, "concurrent clients", 11.5, INK2, "middle")
    b += text(24, top - 14, unit, 11.5, INK2)
    ends = []
    for label, ys, color, dashed in series:
        pts = " ".join(f"{X(i):.1f},{Y(v):.1f}" for i, v in enumerate(ys))
        dash = ' stroke-dasharray="6 4"' if dashed else ""
        b += f'<polyline points="{pts}" fill="none" stroke="{color}" stroke-width="2"{dash} stroke-linejoin="round"/>\n'
        for i, v in enumerate(ys):
            b += f'<circle cx="{X(i):.1f}" cy="{Y(v):.1f}" r="4" fill="{color}" stroke="{SURFACE}" stroke-width="2"/>\n'
        ends.append([Y(ys[-1]), label, ys[-1]])
    ends.sort()
    for k in range(1, len(ends)):  # keep end labels at least 15 px apart
        ends[k][0] = max(ends[k][0], ends[k - 1][0] + 15)
    for y, label, v in ends:
        b += text(left + plot_w + 10, y + 4, f"{label} {v:.0f}", 12, INK, weight="600")
    b += text(24, h - 12, note, 11, INK2)
    desc = "; ".join(f"{l}: " + ", ".join(f"c={x} {v:.0f}" for x, v in zip(xs, ys)) for l, ys, _, _ in series)
    open(os.path.join(OUT, name), "w").write(svg(w, h, title, desc, b))


def main():
    os.makedirs(OUT, exist_ok=True)
    live = json.load(open(os.path.join(FQ, "phaseD_summary.json")))
    L = {(r["arm"], r["c"]): r for r in live}
    names = {"direct": "Direct vLLM", "baton": "Baton", "bifrost": "Bifrost", "litellm": "LiteLLM"}
    cs = [1, 4, 8, 16, 32]
    live_note = "Live: vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, 1x RTX 2000 Ada, streaming, 96 output tokens. Baton 4433b7e."
    lines("live_ttft_p50.svg", "Time to first token, p50 (live GPU)",
          "Same model and GPU for every arm; gateways on the same host as vLLM; 2 interleaved rounds",
          cs, [(names[a], [L[(a, c)]["ttft_ms_p50"] for c in cs], COLOR[names[a]], a == "direct")
               for a in ("direct", "baton", "bifrost", "litellm")], "milliseconds", live_note)
    hbar("live_throughput_c32.svg", "Completed requests per second at 32 clients (live GPU)",
         "The GPU is the bottleneck: Direct, Baton and Bifrost are equal; LiteLLM (default proxy, 1 worker) is lower",
         [(names[a], L[(a, 32)]["rps"], COLOR[names[a]]) for a in ("direct", "baton", "bifrost", "litellm")],
         "req/s", lambda v: f"{v:.2f}", live_note)
    hbar("live_gateway_memory.svg", "Gateway resident memory under live load (c=32)",
         "Peak RSS of the gateway process tree during the 32-client runs",
         [(names[a], L[(a, 32)]["gw_rss_mb_max"], COLOR[names[a]]) for a in ("baton", "bifrost", "litellm")],
         "MiB", lambda v: f"{v:.0f}", live_note)
    hbar("live_gateway_cpu.svg", "Gateway CPU time per completed request (live, c=32)",
         "Process-tree utime+stime over the run divided by successful requests (includes idle background CPU)",
         [(names[a], L[(a, 32)]["gw_cpu_ms_per_req"], COLOR[names[a]]) for a in ("baton", "bifrost", "litellm")],
         "ms", lambda v: f"{v:.1f}", live_note)
    sim = json.load(open(os.path.join(ASC, "competitive_local_benchmark_summary.json")))["nonstream_1k_c32"]
    hbar("gateway_only_throughput.svg", "Gateway-only throughput: simulated upstream, 1 KiB, c=32",
         "Instant mock upstream, one CPU core per gateway. Measures gateway work only, NOT inference speed",
         [("Mock alone", sim["direct"]["median_rps"], COLOR["Direct vLLM"])] +
         [(names[a], sim[a]["median_rps"], COLOR[names[a]]) for a in ("baton", "bifrost", "litellm")],
         "req/s", lambda v: f"{v:,.0f}", "Operation Ascension P1, 2 vCPU host, medians of 3 interleaved rounds. reports/ascension/05_*.md")
    pb = json.load(open(os.path.join(FQ, "phaseB_summary.json")))["per_arm"]
    labels = {"A_direct": "A  Direct vLLM", "B_litellm": "B  LiteLLM", "C_baton": "C  Baton, transparent",
              "D_baton_repair": "D  Baton + escape repair", "E_direct_client_repair": "E  Direct + client repair",
              "F_direct_sequential": "F  Direct, sequential calls", "S2_baton_sequential": "S2 Baton, sequential calls"}
    colors = {"A_direct": COLOR["Direct vLLM"], "B_litellm": COLOR["LiteLLM"], "C_baton": COLOR["Baton"],
              "D_baton_repair": COLOR["Baton"], "E_direct_client_repair": COLOR["Direct vLLM"],
              "F_direct_sequential": COLOR["Direct vLLM"], "S2_baton_sequential": COLOR["Baton"]}
    rows = [(labels[a], pb[a]["success"], colors[a]) for a in labels]
    hbar("agent_task_success.svg", "Verified agent tasks completed (of 60 runs)",
         "30 tasks x 2 repetitions, Qwen2.5-7B-Instruct-AWQ on vLLM 0.34.0; escape repair is model-specific and opt-in",
         rows, "of 60", lambda v: f"{v:.0f}", "Final qualification Phase B; verifier in a bubblewrap sandbox. reports/final-qualification/AGENT_CORRECTNESS.md", left=230, domain=60)
    print("wrote", sorted(os.listdir(OUT)))


if __name__ == "__main__":
    main()
