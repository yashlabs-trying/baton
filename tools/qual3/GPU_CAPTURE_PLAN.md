# GPU deployment and upstream capture plan (prepared, not run)

No GPU was rented or activated.

## Frozen inputs

- Candidate source `c30a255`; bundle `a7fdd8c6...`.
- Q3 manifest `282234B92D...`, 160 tasks, seed 20261202.
- vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, Qwen2.5 chat template
  `cd8e9439...`, actual context limit must be recorded from startup.
- LiteLLM 1.111.1 proxy.

## Deployment order

1. Verify bundle SHA and binary SHA on the pod.
2. Start vLLM with `--enable-auto-tool-choice --tool-call-parser hermes`,
   `--max-model-len` recorded explicitly, `--served-model-name` frozen.
3. Verify tokenizer and template digests against profiles/models.
4. Start LiteLLM proxy with Q2 config shape (`hosted_vllm`), master key from
   secret, retries disabled.
5. Start Baton native and raw gateways from frozen configs.
6. Run smoke on development-visible tasks; record GPU/VRAM/model revisions.
7. Calibrate runtime on development-visible tasks only; choose the largest
   frozen tier from runtime, never from success.

## Capture design

Use a passive loopback capture proxy only for diagnostic replays, not for
performance arms. It records, per model invocation:

- arm, task_id, logical_request_id, attempt_id
- client request SHA-256 and byte length
- upstream request SHA-256, byte length, endpoint, model
- effective prompt text SHA-256, token count if tokenizer available
- generation config SHA-256 (temperature, top_p, seed, max_tokens, stop,
  tool_choice, tools hash)
- response status, finish reason, usage, raw response SHA-256
- for streaming: event count, first/last event hash, terminal seen
- tool-call count, names, argument hashes, escaping class
- tool execution result and verifier result

Never log Authorization, API keys or full secrets. Synthetic prompts only.
If capture changes timing, record it and exclude those runs from latency.

## First-divergence procedure

For each discordant pair: compare client hash, upstream hash, prompt hash,
generation-config hash, raw output hash, parsed tool calls, tool results,
verifier. Label the earliest differing stage. Do not infer causality from a
downstream difference.

## Stop conditions

- No spend/GPU without explicit authorization.
- Stop before a new expensive experiment if <10 minutes remain.
- Export and checksum evidence before process shutdown.
- Stopping processes does not stop billing; request pod termination manually.
