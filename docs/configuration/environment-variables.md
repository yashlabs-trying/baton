# Environment variables

Baton reads secrets from environment variables whose **names you choose in the
config**, plus two fixed variables for profiling. It reads them once at startup.

| Variable | Set by config key | Purpose | Required |
|---|---|---|---|
| any name, e.g. `BATON_TOKEN` | `auth.tokens[].token_env` | a client bearer token | when that token is configured |
| any name, e.g. `VLLM_API_KEY` | `backend.api_key_env` | key Baton sends upstream; never forwarded to clients or logged | if the upstream needs one |
| any name | `providers[].api_key_env`, `access_key_env`, `secret_key_env`, `session_token_env` and the same keys under `providers[].tenants` | hosted-provider credentials (experimental engine) | per provider |
| any name, e.g. `BATON_CACHE_KEY` | `backend.cache_isolation.key_env` | secret (≥ 32 bytes) for per-tenant cache salts; keep it stable | with `cache_isolation.mode: tenant` |
| any name | `sessions.hash_key_env` | HMAC key for session and prompt hashes; stable across restarts if journals are compared | no (a random per-process key is used) |
| `BATON_PPROF_ADDR` | — | serve Go pprof on this address; loopback addresses only unless the next variable is set | no |
| `BATON_PPROF_ALLOW_REMOTE=1` | — | allow a non-loopback pprof address. Do not set in production | no |

Startup fails, naming the variable but not printing any value, when a
`token_env` variable is empty or when the cache-isolation key is shorter than
32 bytes. An empty `backend.api_key_env` is allowed (Baton then sends no
`Authorization` header upstream), because local inference servers often run
without a key. `batonctl configcheck` validates the file's structure and does
not read these variables, so run it in any environment.

Command-line flags override two config values: `-addr` (`server.addr`) and
`-log-level` (`telemetry.log_level`). See [CLI](../reference/cli.md).

Example (systemd `EnvironmentFile`, Docker `--env-file`, or a shell):

```bash
BATON_TOKEN=4f9c…            # openssl rand -hex 32
VLLM_API_KEY=…
BATON_CACHE_KEY=…            # openssl rand -hex 32
```

Keep these files out of version control and readable only by the Baton user.
