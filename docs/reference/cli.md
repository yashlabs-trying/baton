# Command-line reference

## baton

```
baton [-config path] [-addr host:port] [-log-level level] [-version]
```

| Flag | Default | Meaning |
|---|---|---|
| `-config` | `configs/baton.yaml` | YAML configuration file |
| `-addr` | from `server.addr` | override the listen address |
| `-log-level` | from `telemetry.log_level` | `debug`, `info`, `warn` or `error` |
| `-version` | — | print `baton <version> (<commit>, <build date>, <go version>)` and exit |

Exit status is 0 after a clean shutdown and non-zero when the configuration
is invalid or the listener cannot start (the error is printed on stderr as
`fatal: …`). Signals: SIGTERM and SIGINT start a graceful drain
(`server.shutdown_timeout`).

Environment variables: [environment variables](../configuration/environment-variables.md).

## batonctl

```
batonctl <command> [flags]
```

| Command | Flags | Purpose |
|---|---|---|
| `configcheck` | `-config path` | parse and validate a config file without starting the server; prints model, backend, execution and mode as JSON, exit status 1 on error. Does not read secret environment variables |
| `profiles` | `-profiles dir` | list the model profile ids found in a directory (JSON) |
| `render` | `-request file` (or `-` for stdin), `-model id`, `-profiles dir` | render the pinned chat template for an OpenAI chat request, exactly as the raw path would send it |
| `validate` | `-schema file -args file`, or `-request file -tool name -args file` | validate tool arguments against a JSON Schema (or a tool declared in a request); prints `{"valid": …, "violations": […]}` |
| `parse` | `-fixtures file`, `-chunk n`, `-out file` | run the Hermes parser over a fixture JSONL file (development and differential testing) |
| `version` | — | print the version |

Examples:

```bash
batonctl configcheck -config examples/vllm/baton.yaml
batonctl profiles -profiles profiles/models
echo '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}]}' \
  | batonctl render -request - -model qwen2.5-0.5b-instruct
```
