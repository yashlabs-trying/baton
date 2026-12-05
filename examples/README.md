# Examples

Every example here was run against Baton 0.3.0-rc.1 before release
(`reports/launch/INSTALLATION_VERIFICATION.md`). Unless stated otherwise they
use the quick-start setup: Baton on `127.0.0.1:8080`, client token
`BATON_TOKEN`, model `qwen2.5-0.5b-instruct`, and either a real vLLM server or
the GPU-free mock in `quickstart/`.

| Directory | What it shows | Needs |
|---|---|---|
| [`quickstart/`](quickstart/) | Baton + a stdlib-only mock upstream; the 5-minute path | Python 3.8+ |
| [`curl/`](curl/) | Raw HTTP: health, models, chat, streaming, tool call, 401 | curl |
| [`python/`](python/) | OpenAI Python SDK, normal and streaming | `pip install openai` |
| [`javascript/`](javascript/) | OpenAI JS SDK, normal and streaming | Node 18+, `npm install` |
| [`go/`](go/) | Go standard library client, normal and streaming | Go 1.24+ |
| [`agent-tool-calling/`](agent-tool-calling/) | A tool-calling loop that reads Baton's invalid-output headers | `pip install openai` |
| [`docker/`](docker/) | Baton container + mock upstream with Docker Compose | Docker with Compose v2 |
| [`vllm/`](vllm/) | Baton in front of a real vLLM server | NVIDIA GPU, vLLM |
| [`configurations/`](configurations/) | Production, multi-tenant, strict-reject and custom-model configs | — |
| [`opencode/`](opencode/) | OpenCode pointed at Baton | OpenCode |

Configs reference `profiles/models` relative to the working directory: run
`baton` from the repository root or from the root of an extracted release
archive.
