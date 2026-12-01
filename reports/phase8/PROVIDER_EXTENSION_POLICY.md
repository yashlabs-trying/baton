# Provider extension policy

Implemented `security.allowed_unknown_fields`:
- default empty -> strict `DisallowUnknownFields` unchanged.
- explicit deployment allowlist only; client cannot choose.
- allowed fields are removed from the typed decode but remain in `RawBody`, so OpenAI-wire forwarding preserves them.
- validation rejects sensitive/routing names (`base_url`, `api_key`, `authorization`, `token`, `headers`, `backend`, `tenant`, `budget`, `retries`, `timeout`, `provider`, `x-baton*`) and invalid characters.
- cross-protocol paths cannot forward unmodelled extensions; allowlist should be used only for harmless fields.

Live Round 2 case `foo` remains rejected by default; a deployment can opt in. This is the minimal safe migration policy.
