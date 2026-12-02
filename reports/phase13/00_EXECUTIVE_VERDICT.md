# Phase 13 executive verdict

Branch `feature/phase13-extreme-inference-optimization`, baseline `5e36c6a` (snapshot of baton-qual7-ultimate5h-2026-12-02_1.zip), candidate `357b142`.

**Verdict: the 70-90% large-request target is met for every large size (1-32 MiB; smallest reduction 71.0% at 1MiB) in the final sweep. No small-request
regression. Schema compatibility improved with oracle-verified exact translations. Cache, backend and waste pillars are
documented, partly pre-existing, and the rest is prepared for live validation, which was not run.**

## What changed
- One strict pass now validates the request and locates large strings; the typed decode runs on a few-KB skeleton.
  Strings are unquoted once, with an 8-byte SWAR classifier. The body read is sized by Content-Length, and an
  opt-in body-bytes budget can bound memory.
- Compiled tool schemas are cached per tenant (bounded LRU).
- Gemini tool schemas get keyword-aware, exact translations, with an independent oracle; an opt-in, recorded
  `closed_objects` relaxation is available. The gateway still enforces the original schema on every call.
- 1 correctness fix in the strict scanner (split UTF-8 before a closing quote was accepted with chunked feeding).

## Headline numbers (all local, all measured)
- Gateway-added latency over direct at c=1, final build vs previous build:
  - 100KiB: 2.95 ms -> 1.07 ms (63.6% less)
  - 1MiB: 22.96 ms -> 6.65 ms (71.0% less)
  - 4MiB: 75.07 ms -> 21.41 ms (71.5% less)
  - 8MiB: 159 ms -> 37.91 ms (76.2% less)
  - 16MiB: 282 ms -> 78.10 ms (72.3% less)
  - 32MiB: 693 ms -> 160 ms (76.9% less)
- In-process handler, per-commit ablation, 1 MiB: 20.952 ms -> 5.994 ms; 8 MiB: 137.353 ms -> 35.438 ms.
- Small requests: an interleaved A/B (10 alternating rounds) shows 1 KiB handler
  -4.2% (nostore) and
  -4.4% (store) vs baseline: no regression beyond 5%.
- Tool-schema compile per request: 24 tools 194 us -> 11 us (cache hit).
- Gemini: the former check refused 317 of 1000 Composio schemas. Exact translation recovers
  13; opt-in closed_objects recovers 190. The oracle agrees on 277/277 translated schemas
  over 289,245 instances; the negative control is caught 11/12 (the one miss is a no-op corruption).

## What was not done
- No live GPU, AICredits or Composio runs (not authorized). Every live claim is a prepared hypothesis (report 25).
- Margin: the smallest large-size reduction (1MiB, 71.0%) comes from one sweep run. The main sweep
  (Phase 13 build before the final two mechanisms) measured 62.9% at 1 MiB, and the in-process ablation 1 MiB step is
  -71.4%. Below 1 MiB the reduction is smaller (100 KiB:
  63.6%). The largest remaining per-request cost is IR string
  materialization (deferred OPP-11).
- 12-hour championship: not executed, as instructed.
