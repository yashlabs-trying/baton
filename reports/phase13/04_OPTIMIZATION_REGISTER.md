# Optimization register

45 opportunities; status counts: deferred 11, existing 13, implemented 13, implemented_opt_in 2, prepared_live_test 2, rejected 4.

| id | pillar | title | status | commits | evidence |
|---|---:|---:|---:|---:|---:|
| OPP-01 | P1 | Strict-scanner string fast path | implemented | 6cf88b7 | BenchmarkP13Stage strict_scan 1 MiB 2.70 -> 1.70 ms (with SWAR) |
| OPP-02 | P1 | Eight-byte (SWAR) plain-run classifier | implemented | b6e4ffe | exhaustive byte x offset and pair tests, fuzzed; ablation 1 MiB 7.90 -> 6.47 ms |
| OPP-03 | P1 | Single strict pass + skeleton typed decode | implemented | 69f1b0d | ablation 1 MiB 20.16 -> 13.08 ms, 13.7 -> 8.7 MB/op; differential fuzz vs former decoder |
| OPP-04 | P1 | Validating UnquoteString instead of json.Unmarshal for content | implemented | 6cf88b7,9c4fc0b | fuzzed against encoding/json |
| OPP-05 | P1 | Drop redundant json.Valid before json.Compact | implemented | e4e30df | fuzzed Compact/Valid equivalence |
| OPP-06 | P1 | Content-Length-sized body read | implemented | f21404e,f42ecd5 | 1 MiB handler 5.6 -> 3.9 MB/op; stalled-client test |
| OPP-07 | P1 | In-flight body-bytes admission budget | implemented_opt_in | f21404e | fresh-process overload run (memory report) |
| OPP-08 | P1 | Stream prompt-hash encoding into the HMAC | implemented | c77cd3d | byte-identity fuzz vs former hash |
| OPP-09 | P1 | Hash the raw messages span | rejected | - | would change stored prompt_hash values and make them protocol-dependent |
| OPP-10 | P1 | Flush the response before session recording | deferred | - | store-mode 1 KiB handler 104 us vs 54 us without store; changes turn-ordering guarantees for loop detection and budgets, so it needs an owner decision |
| OPP-11 | P1 | Lazy IR content (no Go string materialization when forwarding raw) | deferred | - | UnquoteString still allocates ~1.2 MB per 1 MiB request; many IR consumers (token estimate, session inference, MASI) read text |
| OPP-12 | P1 | Scanner key-set allocation reduction | deferred | - | 10,857 allocs per 1 MiB request in the scanner; modest expected gain |
| OPP-13 | P1 | Pool request buffers | rejected | - | body bytes are aliased into IR RawBody and forwarded; pooling needs lifetime tracking across retries |
| OPP-14 | P1 | Replace encoding/json with bytedance/sonic | rejected | - | new heavy dependency with JIT/assembly; duplicate-key semantics differ from Baton's strict contract; scan+skeleton already removed the largest pass |
| OPP-15 | P1 | encoding/json/v2 | deferred | - | toolchain is go1.24.7; experimental API |
| OPP-16 | P1 | simdjson-go tape parsing | rejected | - | AVX2-only, builds a second full representation, no duplicate-key detection |
| OPP-17 | P1 | Overlap body read with incremental scan | deferred | - | only helps when client upload is slower than scanning; requires restructuring admission |
| OPP-18 | P1 | Return heap to the OS after large bursts | deferred | - | RSS stays near the burst peak after high-concurrency cells (see sweep peak RSS) |
| OPP-19 | P1 | Skip skeleton for small bodies | deferred | - | 1 KiB decode stage +1.5% (+3 allocs); interleaved handler A/B shows no regression |
| OPP-20 | P2 | Per-tenant compiled tool-schema cache | implemented | c2d46e0 | 24 tools 218 -> 12 us; 64 Composio tools 760 -> 49 us; cached==uncached validation on 200 schemas |
| OPP-21 | P2 | Transformation class taxonomy (classes 1-5) | existing | - | MASI (Phase 10-11) applies class-limited transformations bound to runtime identity |
| OPP-22 | P2 | Zero-extra-inference repair | existing | - | reliability repair policies; no hidden inference added in Phase 13 |
| OPP-23 | P2 | Profile promotion only with live evidence | existing | - | no profile changed in Phase 13 |
| OPP-24 | P3 | Observed vs estimated cache tokens | existing | - | usage.CacheObserved and per-provider cached-token mapping already present |
| OPP-25 | P3 | vLLM/SGLang KV-event residency tracking | prepared_live_test | - | vLLM KVEventsConfig (ZMQ publisher); would add a ZMQ transport dependency, which the constraints rule out as default; design + live test prepared |
| OPP-26 | P3 | Prefix identity for affinity | existing | - | Phase 11 affinity table |
| OPP-27 | P3 | OpenAI prompt_cache_key passthrough | existing | - | raw-body forwarding preserves unknown-but-allowed members byte for byte |
| OPP-28 | P3 | Anthropic cache_control injection | deferred | - | needs live cost evidence; would alter request content |
| OPP-29 | P3 | cache_salt tenant isolation | existing | - | Phase 11 |
| OPP-30 | P4 | Backend capability probe (max_model_len) | deferred | - | no live backend available in Phase 13 |
| OPP-31 | P4 | Token-aware admission | existing | - | requestInputBytes and profile context limits |
| OPP-32 | P4 | Runtime identity binding on route change | existing | - | applySchemaIntelligence checks backend name; pool replicas share one configuration (verified by inspection) |
| OPP-33 | P4 | Single attempt budget across retries | existing | - | Phase 11 attempt accounting |
| OPP-34 | P5 | Tool-catalog recompilation waste | implemented | c2d46e0 | see P2 cache |
| OPP-35 | P5 | Repeated tool-call loop signals | existing | - | session store signals |
| OPP-36 | P5 | Opt-in tool-catalog trimming | deferred | - | changes model-visible context; never default; needs live accuracy evidence |
| OPP-37 | P5 | Regeneration audit metrics | existing | - | recovery metrics |
| OPP-38 | P5 | Client-disconnect cancellation | existing | - | backend Cancellation capability |
| OPP-39 | P6 | Keyword-position-aware Gemini schema walk | implemented | 706b335 | correctness fix: in 2 Composio schemas the former check reported a property name as the offending keyword; in none was that the only cause, so it recovers no schema of this corpus by itself (erratum to the 706b335 commit message) |
| OPP-40 | P6 | Exact Gemini translations | implemented | 706b335,see report 17 | 100 translated schemas agree with independent oracle on every instance |
| OPP-41 | P6 | Dialect-correct $ref siblings | implemented | 706b335 | unit tests per dialect |
| OPP-42 | P6 | closed_objects generation relaxation | implemented_opt_in | b59e1db | recovers 190 of 317; oracle: all 177 relaxed schemas only widen |
| OPP-43 | P6 | Native parametersJsonSchema path | prepared_live_test | - | documented field, mutually exclusive with parameters; LiteLLM uses it for root unions; per-model acceptance unverified |
| OPP-44 | P6 | Early refusal of non-null type unions | implemented | 706b335 | 1 schema newly refused before any network call (previously sent and expected to fail upstream) |
| OPP-45 | P6 | OpenAPI nullable dialect mixing | deferred | - | Gemini honours it, JSON Schema validators (incl. Baton's) ignore it; owner decision on authoritative dialect |
