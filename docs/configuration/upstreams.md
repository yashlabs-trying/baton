# Upstreams and models

Baton serves **one default model** from one upstream (or a pool of identical
replicas). Optionally, experimental `providers` and `routes` add more model
names that go to other OpenAI-compatible or hosted APIs
([hosted providers](../integrations/hosted-providers.md)).

## The upstream

```yaml
backend:
  name: vllm                        # label used in logs and metrics
  type: openai                      # OpenAI-compatible HTTP API
  base_url: "http://127.0.0.1:8000" # no trailing /v1
  api_key_env: VLLM_API_KEY         # optional; sent upstream as a bearer token
  model: qwen2.5-7b-instruct-awq    # what the upstream calls the model
  timeout: 600s                     # wait for response headers
security:
  allowed_backend_hosts: ["127.0.0.1"]
```

- `base_url` is the server root. Baton calls `/v1/chat/completions`, and on
  the raw path `/v1/completions`, plus a health endpoint for `/readyz`.
- `backend.model` replaces the client's model name in the forwarded request.
- `api_key_env` names the environment variable with the upstream key. The
  key is never returned to clients, logged or included in error bodies.
- `allowed_backend_hosts` makes startup fail if `base_url` (or a replica or
  provider URL) points anywhere else. Empty means any host.

`name` also selects connection defaults: when every upstream is self-hosted
(`vllm`, `sglang`, `llamacpp`, `tgi`, `lmdeploy`), pooled connections are
closed after 4 s idle; otherwise after 90 s. vLLM and SGLang (uvicorn) close
idle keep-alive connections after 5 s, and a pool that keeps them longer
races with that close: in a reproduction through an SSH tunnel, a 90 s pool
produced 23 upstream 502s in 960 bursty requests, the 4 s default none. If
you set `idle_conn_timeout` yourself, keep it below the upstream's keep-alive
minus one round trip.

### Declared capabilities

```yaml
backend:
  capabilities:
    native_tool_parsing: true   # upstream returns structured tool_calls
    structured_output: true     # upstream supports response_format / guided decoding
    raw_completion: true        # upstream has /v1/completions (needed for the raw path)
    usage: true                 # upstream reports token usage
    cancellation: true          # closing the connection stops generation
```

Baton never probes these; it trusts what you declare and fails at startup on
inconsistent combinations (for example `execution: raw` without
`raw_completion`).

### Replicas

```yaml
backend:
  name: vllm
  model: qwen2.5-7b-instruct-awq
  replicas:
    - {name: gpu0, base_url: "http://10.0.0.11:8000"}
    - {name: gpu1, base_url: "http://10.0.0.12:8000"}
  routing:
    policy: cache_load          # cache_load | session | least_loaded | round_robin
```

Every replica must run the same model, weights, chat template, parser and
engine version: the pool chooses where a request runs, never what runs.
`cache_load` keeps a session on the replica that likely holds its prefix cache
unless another is cheaper by `switch_margin_tokens`. Replica pools are tested
against mock upstreams; they have no live multi-GPU qualification.

## Models and profiles

`model.id` must name a **model profile**: a directory under
`server.profiles_dir` (default `profiles/models`) with a `profile.yaml`.
Shipped profiles:

| Profile | Native path | Raw path (Baton renders the template) |
|---|---|---|
| `qwen2.5-0.5b-instruct` | yes | yes (pinned ChatML template, Hermes parser) |
| `qwen2.5-7b-instruct-awq` | yes (live-qualified on vLLM) | yes |
| `qwen2.5-coder-7b-instruct-awq` | yes | no |
| `llama-3.1-8b-instruct-awq` | yes | no |
| `hermes-3-llama-3.1-8b-awq` | yes | no |

For any other model served by vLLM or SGLang with a tool parser, a
**native-only** profile is enough — about a dozen lines, no chat template
([example](../../examples/configurations/custom-model/profiles/models/my-llama-3.1-8b/profile.yaml)).
Profile fields are described in [model profiles](../reference/model-profiles.md).

### Model names clients may send

A request's `model` may be any of: the profile id, the profile's
`backend_model`, `backend.model`, `default`, `baton`, or a name in
`model.aliases`. Anything else is rejected with 400 `model_not_found`, which
lists the served names. `GET /v1/models` returns the profile id (and any
route names).

```yaml
model:
  id: qwen2.5-7b-instruct-awq
  aliases: [gpt-4o-mini, coder]   # for clients with a hard-coded model name
```

Baton replaces the alias with `backend.model` in place in the forwarded body;
it does not re-encode the request.

## Execution paths

| `model.execution` | What happens | Needs |
|---|---|---|
| `native` | The upstream renders the chat template and parses tool calls; Baton validates the returned calls. | `native_tool_parsing` and an upstream tool parser (vLLM `--enable-auto-tool-choice --tool-call-parser …`) |
| `raw` | Baton renders the pinned chat template, calls `/v1/completions`, and parses Hermes tool blocks itself. | `raw_completion` and a profile with a pinned template (Qwen2.5 profiles) |
| `auto` (default) | `native` when the request has no tools or the upstream parses tools; otherwise `raw` if available; otherwise a typed capability error. | — |

There is no silent fallback that changes tool semantics. The raw path exists
for servers without a trusted tool parser (llama.cpp server, older engines);
on vLLM and SGLang use `native`.

## Timeouts and limits for long agent turns

| Key | Default | Guidance |
|---|---|---|
| `backend.timeout` | 10 m | time to first response header; covers long queues and prefill |
| `server.request_timeout` | off | end-to-end limit per request; set it if clients need a hard bound (→ 504) |
| `server.write_timeout` | off | leave off for streaming; it would cut long streams |
| `backend.max_response_bytes` | 32 MiB | non-streaming upstream body cap |
| `backend.max_retries` | 0 | retries happen only before response headers, never after a byte reached the client |

When a client disconnects, or a deadline passes, Baton cancels the upstream
request; vLLM stops generating (measured: running requests back to 0 within
0.22 s after a disconnect).
