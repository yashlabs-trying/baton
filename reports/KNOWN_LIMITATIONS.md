# Known limitations (consolidated)

This is the release-facing summary. Detailed environment, protocol, parser,
recovery, and operations limitations are in `docs/KNOWN_LIMITATIONS.md`.

## Evidence scope

- Local validation uses a deterministic mock backend and CPU only. It proves
  gateway behavior, not model quality or inference throughput.
- BatonBench's Python mock adds a full HTTP hop and GIL contention. Its sequential
  RPS ratio is a harness limitation; Go pre/post-backend timings are authoritative
  for gateway overhead.
- Only OpenAI Chat/OpenCode/vLLM have live task evidence from earlier phases.
  Anthropic Messages and OpenAI Responses are fixture-tested, not real-client
  tested. SGLang, Claude Code, Codex, and second model families remain blocked.
- LiteLLM has not been executed; it is reported as NOT TESTED.
- Docker was not built or run. TLS termination was not live-tested.
- No multi-replica scheduling, KV-cache-aware routing, distributed rate limit,
  RBAC, or exactly-once tool execution.
- Session budgets are opt-in, per-process, and bounded in memory.
- No context-length enforcement before generation; no tokenizer integration.
- Schema validity does not prove semantic correctness of a tool call.
- Long-duration (12–15 h) soak and sealed championship tasks were not run.
