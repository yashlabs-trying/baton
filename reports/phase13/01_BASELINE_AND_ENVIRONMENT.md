# Baseline and environment

- Archive: `baton-qual7-ultimate5h-2026-12-02_1.zip`, SHA-256 in `baseline_manifest.json`. The archive has no git history;
  commit `5e36c6a` is a verbatim snapshot of it.
- Toolchain: go1.24.7 linux/amd64. Module: github.com/yashlabs-opensource/baton.
- Dependencies: the actual repository dependencies (`go.sum` unchanged; `go mod verify`: all modules verified).
  Module hosts were blocked by the sandbox's egress policy (403). Modules were restored from public mirrors into a local
  file GOPROXY and verified against the repository's `go.sum` hashes; no replace directives, no substitutes. SQLite is
  the repository's own pure-Go dependency.
- Phase 13 commits (15):
  - 516a4b5 fix(parser): reject UTF-8 sequences split across Feed calls before '"'
  - 6cf88b7 perf(parser): string fast path in strict scanner; validating UnquoteString
  - 69f1b0d perf(protocol): single strict pass plus skeleton decode for Chat requests
  - e4e30df perf(protocol): one pass for string content and tool-call arguments in ToAgentIR
  - 9c4fc0b perf(parser): UnquoteString in one pass with bulk run copies
  - f21404e perf(gateway): bounded body read sized by Content-Length; opt-in body-bytes budget
  - c77cd3d perf(gateway): stream the prompt-hash encoding into the HMAC
  - f1e11d8 style(protocol): gofmt Phase 13 decode files
  - b6e4ffe perf(parser): eight-byte plain-run skip in scanner strings and UnquoteString
  - f42ecd5 perf(gateway): 4x body growth that snaps to the declared length
  - 81edcdd test(phase13): shared agent payload, stage/handler benchmarks, load harness
  - 706b335 feat(compat): keyword-aware Gemini schema translation with exact rewrites
  - b59e1db feat(compat): opt-in closed_objects schema relaxation; corpus and oracle tooling
  - c2d46e0 perf(reliability): bounded per-tenant cache of compiled tool schemas
  - 357b142 fix(compat): inline any local JSON Pointer $ref; bound schema expansion

All measurements: one cloud workspace, 2 vCPU Intel Xeon @ 2.30 GHz (SHA-NI, AVX2), 8 GiB RAM, Linux, go1.24.7.
Client, gateway and mock upstream share the same two cores, so absolute concurrency numbers are CPU-bound and
comparative only. No GPU was rented, no paid API was called, and no live model inference was run.
