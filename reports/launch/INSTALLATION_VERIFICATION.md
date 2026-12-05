# Installation and onboarding verification — 0.3.0-rc.1

Release commit `cd5af0d`. Host: Ubuntu 24.04 linux/amd64, Python 3.13, Node 22,
curl. Raw output: [`raw/onboarding/`](raw/onboarding/), [`raw/artifacts/`](raw/artifacts/).

## Onboarding test (brief §13): README only

A clean directory, the release archive standing in for the download (the
release is not published yet), and only the commands printed in the README
(`raw/onboarding/readme_walkthrough.sh`, output beside it):

| Step | README section | Result |
|---|---|---|
| Verify checksum | Installation | `baton_0.3.0-rc.1_linux_amd64.tar.gz: OK` |
| Extract, `./baton -version` | Installation | `baton 0.3.0-rc.1 (cd5af0d…, …, go1.26.11)` |
| Start mock upstream and Baton | Quick start | both listening; one `baton listening` log line |
| Normal request | Quick start | 200, `Hello from the mock upstream. You said: Hello Baton` |
| Streaming (`"stream":true`) | Quick start | SSE chunks ending in `data: [DONE]` |
| Tool call (`tools` array) | Quick start | 200, `finish_reason: tool_calls`, validated arguments |
| Invalid tool call (`bad-args`) | Quick start | 200 with `X-Baton-Invalid-Output: delivered`, `X-Baton-Error-Code: schema_invalid` |
| Logs | Quick start / Configuration | `model_output_invalid` record, no content, no token |
| Controlled error | Security | 401 `invalid_api_key` without a token |
| Clean stop (`kill %2`) | Quick start | `shutting down` logged, exit status 0 |

The same sequence plus upstream-down (502 `not_dispatched`, readiness 503),
metrics, model list and log checks runs as `scripts/smoke_quickstart.sh`
(16 checks) — passed against the source build, the extracted archive and,
in its no-start mode, the container. CI runs it on every change.

## Install paths

| Path | Verified | How |
|---|---|---|
| Linux amd64 release archive | yes | checksum, extract, version, quick start |
| Linux arm64 release archive | partly | built, checksummed, static ELF aarch64; not executed (no arm64 host) |
| macOS amd64 / arm64 archives | partly | built, checksummed, Mach-O; not executed |
| Windows amd64 zip | partly | built, checksummed, PE32+ `baton.exe`/`batonctl.exe`; PowerShell steps not executed |
| Container image | yes (with the sandbox CA lines) | see [Docker verification](DOCKER_VERIFICATION.md) |
| From source (`make build`) | yes | go1.26.11 via the `toolchain` line; local go1.24.7 switches automatically |
| `go install` | no — unsupported | module path differs from the repository; documented |
| Upgrade | partly | `batonctl configcheck` on every shipped and example config with the new binary; binary replacement is a file copy |
| Uninstall | by inspection | Baton writes nothing outside configured paths |
| Download URLs | no | the GitHub release does not exist yet; URL pattern matches `build_release.sh` names and the release workflow's upload |

## Examples run against the release build

| Example | Result |
|---|---|
| `examples/python/chat.py` (openai 3.63.0) | non-streaming and streaming OK |
| `examples/javascript/chat.mjs` (openai 7.71.0, Node 22) | non-streaming and streaming OK |
| `examples/go` | non-streaming and streaming OK |
| `examples/curl/requests.sh` | health, models, chat, stream, tool call, 401 OK |
| `examples/agent-tool-calling/agent.py` (valid, `bad-args`) | tool executed / invalid call answered with an error, as documented |
| same with `examples/configurations/reject-invalid-output.yaml` | SDK raises `UnprocessableEntityError` (422), as documented |
| `examples/docker` Compose | OK |
| `examples/vllm` | config validated; not run (no GPU) |
| `examples/configurations/*` | all pass `batonctl configcheck` |

## Defects found by onboarding and fixed before the release commit

| Defect | Fix |
|---|---|
| Docs said logs go to standard error; they go to standard output (`fatal:` startup errors go to standard error) | `docs/reference/metrics.md`, production checklist |
| `batonctl version` in the container printed `dev` | Dockerfile stamps `batonctl` like `baton` |
| Release archives lacked `profiles/` (found earlier in the launch work) | `build_release.sh` ships them; CI checks archive contents |
| Relative `profiles_dir` fails when started from another directory | documented in every install path and in troubleshooting |

## Known installation issues (not fixed)

- `README.md` inside the archives links to `docs/…`, which is not shipped in
  the archive; the links work on GitHub.
- macOS binaries are not notarized; the installation guide gives the
  quarantine workaround for browser downloads.
