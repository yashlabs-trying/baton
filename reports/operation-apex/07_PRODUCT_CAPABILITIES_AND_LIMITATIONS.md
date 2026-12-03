# 07 — Capabilities and limitations

Labels: **IMPL** implemented · **LV-real** locally verified with real dependencies ·
**LV-stub** locally verified, but in a package that could only be built with the
compile-only yaml stub (must be rerun with real yaml.v3) · **LIVE** live-verified
(historical evidence, not re-run) · **EXP** experimental opt-in · **UNQ** not
qualified · **UNS** unsupported.

| Capability | Status | Scope and notes |
|---|---|---|
| OpenAI Chat Completions ingress/egress | IMPL, LV-stub, LIVE (hist.) | Gateway tests pass under the stub; live evidence is from Phase 1/10 |
| Anthropic Messages, OpenAI Responses ingress | IMPL, LV-stub | Unchanged in Apex |
| Provider registry (compat) | IMPL, LV-real | Registered ≠ live-verified; see `docs/` provider matrix |
| Gemini tool-name translation | IMPL, LV-real | Gemini only; stream and non-stream; collisions rejected |
| Tool-catalog shortlist | EXP, LV-real (selector) + LV-stub (gateway) | Research-equivalent on 13,000 differential cases; `tool_choice=auto` only; ≥20 tools. Quality evidence is the historical research (homogeneous catalogs), **UNQ** integrated live |
| Catalog index cache | IMPL, LV-real | Per tenant; 256 entries / 64 MiB LRU |
| Native constrained generation (vLLM 0.10.2) | IMPL (forwarding), **UNQ** live | Via client `response_format`. Runtime contract verified from v0.10.2 source only |
| response_format eligibility (refuse silent drop) | IMPL, LV-stub | 422 `unsupported_capability` |
| vLLM 0.10 response_format + tools rule | IMPL, LV-stub | Only when `generation.runtime: vllm-0.10` is declared |
| response_format validation | IMPL, LV-stub | `observe` default (never rejects; `unsupported_schema` for schemas the validator cannot compile); `enforce` opt-in; `unverified` for unenforced keywords |
| Specialized MASI | EXP, unchanged | Exact runtime match only; mutually exclusive with tool_catalog |
| Deterministic normalization (M14a) | **UNS** (excluded) | Agent-artifact semantics; see 03 |
| Session repeat counters | IMPL, LV-real | In memory, LRU 65,536 keys, reset on restart |
| Session JSONL journal | IMPL, LV-real | Optional; 0600; no rotation |
| SQLite session store | **Removed** | `sessions.sqlite_path` fails validation with a migration message |
| Container image | **UNQ** | Dockerfile updated; not built (module download blocked) |
| Release binaries | **UNQ** | Not built with real yaml.v3 here |

## Known limitations

- **No full-suite run with real dependencies in this environment.** `controlplane`,
  `model`, `gateway`, `cmd/*` evidence is stub-built. This is the single largest gap.
- Tool catalog: a model cannot call a tool it never saw. Recall is bounded by k.
  The hard ambiguous and multi-step cohort stays weak (research: direct 1/60,
  k8 2/60, oracle 11/60). Do not use k2 universally. History compaction that
  drops the first user message changes the shortlist.
- Structured output: streamed validation in `observe` mode is not possible (bytes
  are already sent), so only `enforce` validates streams, by buffering them, which
  costs time to first token. Keywords outside the validator's scope (for example
  `dependentRequired`, `unevaluatedProperties`, complex `$id` scopes) are not
  enforced, and their results are labeled `unverified`.
- `generation.runtime` is an operator declaration. Baton cannot detect the vLLM
  version on the wire.
- Gemini translation: `_h.` names (originals over about 60 characters with escaping)
  are not human-readable for the model.
- Token reductions are not compute reductions. Provider-reported, estimated and
  unknown usage remain distinct (`X-Baton-Usage-Source`).
