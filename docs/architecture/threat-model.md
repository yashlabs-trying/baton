# Threat Model

This model covers a single Baton process in front of one inference backend (or a
pool of identical replicas). It includes bounded pre-header retries,
terminal-stream detection, opt-in session budgets, TLS 1.2 minimum, and startup
config validation. The user-facing summary is in [docs/security.md](../security.md).
It does not cover the GPU host hardening, model weights integrity beyond hashes,
or the sandboxing of external tool execution.

## 1. Assets

- Tenant prompts, tool definitions, tool arguments, and tool results.
- Bearer tokens and backend API keys.
- Session metadata and prompt HMACs.
- GPU/inference capacity.
- Integrity of the tool-call delivery contract (validated-before-commit).

## 2. Trust boundaries

| Boundary | Trust |
|---|---|
| Agent client → gateway | Untrusted input; authenticated to a tenant |
| Gateway → backend | Operator-controlled destination; backend output untrusted |
| Model output → parser/validator | Untrusted bytes |
| Gateway → tool executor | Outside Baton; Baton only proposes validated calls |
| Session store | In-memory counters; optional local JSONL journal (0600) with metadata/hashes, not raw prompts |

## 3. Threats and mitigations

| Threat | Example | Mitigation | Residual |
|---|---|---|---|
| Parser DoS | 100k nested arrays | depth 64, call count, byte caps, linear scanner, fuzz | nested-but-under-limit payloads still consume CPU proportional to bytes |
| Memory exhaustion | slow client + large stream | body cap, per-call/total buffer caps, SSE event cap | kernel socket buffers are outside the process |
| Duplicate-key ambiguity | `{"path":"a","path":"b"}` | parser rejects at every depth | none accepted |
| Malformed JSON repair overreach | missing `}` used to invent args | structural allowlist; required-field schema check; evidence ledger | a structurally valid but semantically wrong call is still possible |
| Tool substitution | model names an undeclared tool | `unknown_tool` error, never substitute/drop silently | client may choose to retry |
| Post-commit retry | backend resets after tool bytes | transaction gate; `uncertain_delivery`; no regeneration | SSE has no transactional ack |
| Retry amplification | gateway + client retries | bounded pre-header retries, never after delivery; `Retry-After` capped | client-controlled retries remain |
| Cross-tenant leakage | shared cache/session keys | tenant from token; session rows carry tenant; prompt HMAC per process key | opt-in `backend.cache_isolation: tenant` adds per-tenant vLLM cache salts; off by default |
| SSRF | user-supplied backend URL | backend URL is operator config, not request data; optional host allowlist | empty allowlist permits any http(s) host by design |
| Credential leakage | tokens in logs/errors | constant-time auth, redaction, no prompt logging, secrets from env | process environment is visible to host admins |
| Prompt injection via tool result | result says “ignore rules” | results are delimited as tool turns; model still may comply | not solvable at the gateway |
| Unauthorized tools | tenant uses a forbidden tool | deny request with names, never filter | allowlist must be configured |
| Ambiguous intent | schema-valid `delete /` | cannot be detected by schema | explicitly not claimed |
| Exactly-once execution | duplicated tool invocation | not guaranteed; `uncertain_delivery` reported | requires executor idempotency keys |
| Timing side channel on auth | token comparison | constant-time compare over all tokens | request timing still varies |

## 4. Authentication and tenancy

- Bearer tokens are configured server-side and mapped to a tenant and optional tool
  allowlist.
- Tokens are compared with `subtle.ConstantTimeCompare` against every configured token;
  no early-exit map lookup on the secret.
- When auth is disabled (development only), all requests are tenant `anonymous`.
- Session IDs are validated (`[A-Za-z0-9._:-]{1,128}`) and scoped by tenant in storage.

## 5. Data handling

- Raw prompts and raw tool arguments are **not** persisted by default.
- Prompt identity is an HMAC-SHA256 over model + messages with a per-process key
  (or an env-supplied key). Changing the key rotates prompt identity.
- Stored tool-call identity is `name + SHA-256(validated arguments)`.
- Error details contain schema paths/codes, not prompt text.
- `allow_prompt_persistence: true` is rejected at config load rather than partially
  implemented.

## 6. Deployment assumptions

- TLS terminates at Baton or a trusted local proxy. Baton supports optional TLS (1.2 minimum)
  cert/key configuration but does not manage certificates.
- The backend is reachable over a trusted network path; Baton does not add mTLS.
- The process runs as an unprivileged user (container defaults to distroless nonroot).
- The optional JSONL journal is on a filesystem not shared with untrusted tenants.

## 7. Out of scope / explicit non-claims

- Sandboxing shell/file tools.
- Preventing a model from choosing a harmful but schema-valid action.
- Guaranteeing exactly-once side effects.
- Protecting against a compromised backend returning malicious tool calls; those are
  validated structurally and against the schema only.
- Multi-tenant isolation of shared KV caches unless `backend.cache_isolation.mode: tenant` is set (vLLM only).

