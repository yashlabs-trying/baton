# llama.cpp server

**Status: tested on CPU in earlier development rounds** (Qwen2.5-0.5B-Instruct
Q4_K_M, protocol and simple task tests); not re-run for this release and not
GPU-qualified.

llama.cpp's server does not provide a tool-call parser Baton relies on, so
Baton uses its **raw path**: it renders the pinned Qwen2.5 ChatML template
itself, calls `/v1/completions`, and parses Hermes `<tool_call>` blocks with
its own byte-level parser. This works only with profiles that pin a raw-path
template (the Qwen2.5 profiles).

Config: [configs/llamacpp.yaml](../../configs/llamacpp.yaml)
(`model.execution: raw`, `capabilities.native_tool_parsing: false`,
`reliability.mode: strict_full`).

```bash
llama-server -m qwen2.5-0.5b-instruct-q4_k_m.gguf --host 127.0.0.1 --port 8001 -c 4096

export BATON_TOKEN=dev-token
./baton -config configs/llamacpp.yaml
```

Notes:

- The GGUF file used in development is pinned by SHA-256 in
  [dependencies](../reference/dependencies.md#model-artifacts).
- llama.cpp may not report token usage; Baton then reports zeros and marks
  usage as unmeasured (`X-Baton-Usage-Measured: false`).
- A prompt above the server's context (`-c`) is rejected by llama.cpp, not by Baton.
- Small CPU models produce invalid tool calls often; this is where the
  invalid-output policy and the raw-path regeneration (R4) matter most.

`batonctl render -request req.json -model qwen2.5-0.5b-instruct` shows the
exact prompt the raw path sends.
