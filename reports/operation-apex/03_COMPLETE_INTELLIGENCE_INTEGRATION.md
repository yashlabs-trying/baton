# 03 — Intelligence integration

## Tool catalog (`round2_large_catalog_lexical_prune_v1`)

**Reference:** `tools/intelligence_lab/lab/interventions.py` `LexicalPrune(k, core,
restore=True)` and `_bm25`, unmodified. **Production:** `internal/toolselect`.

### What the research runner actually did

`episode.py` computes the shortlist once per episode from the **first user message**
and keeps it. A call to a pruned tool is **executed by the normal executor in the same
turn** (it was authorized by the original catalog), and from the **next turn** the
full catalog is sent for the rest of the episode. There was no re-issue and no extra
inference, so the docstring's "exactly one re-issue" is inaccurate.

### Production semantics (equivalent)

- Shortlist = `sorted(core ∩ catalog) + [top-k BM25 over all tools, minus core]`,
  sent in **original catalog order**.
- The shortlist is a pure function of (first user message, catalog, k, core), so it
  is identical on every turn without state. That gives the same stickiness, with no
  session table, no TTL and no cross-tenant state, and it works without session ids,
  across restarts and across failover.
- Restore: if any assistant turn in the request history called a catalog tool the
  shortlist hides, the full catalog is sent (`X-Baton-Tool-Catalog-Restored: true`).
  This is persistent for as long as the history contains that call.
- Every returned call is validated against `OriginalTools`, so a pruned but
  authorized call is accepted and an unknown name is rejected.
- Abstains (request unchanged, reason in a metric) when: fewer than `min_tools`,
  duplicate or empty names, parameters that are not strict JSON, `tool_choice` not
  auto, or a shortlist that would not be smaller.

**Agent cooperation required:** only what agents already do, which is sending history.
If a client compacts history and drops the first user message or the pruned call,
the shortlist or restore can change. A model cannot request a tool it never saw, so
required-tool recall is bounded by k (research: k8 100%, k2 78.3%). No discovery
mechanism was added.

### Differential equivalence

`tools/apex/seldiff`: Python generator + the unmodified reference vs the Go driver.
Cases: catalogs of 19/20/21, 20–400 tools, similar names, equal and absent
descriptions, Unicode (İ, Kelvin sign, CJK, emoji, combining marks), raw parameters
with duplicate keys, `\u` escapes, lone surrogates and Python-specific float
spellings, k ∈ {1,2,4,6,8,12,30}, and histories with kept, pruned and unknown calls.

| Seed | Cases | Eligible | Restores | Mismatches |
|---|---|---|---|---|
| 1 (hashseed 0†) | 3,000 | 2,384 | 1,273 | **0** |
| 2 (hashseed 15838†) | 5,000 | 3,988 | 2,099 | **0** |
| 3 (hashseed 23757†) | 5,000 | 4,065 | 2,212 | **0** |
| Baseline selector, seed 1 | 3,000 | 2,387 | 1,294 | 2,205 (1,466 different sets) |

† Correction (final closure, 2026-12-04): these runs used `python3 -I`, which
implies `-E` and ignores `PYTHONHASHSEED`, so each ran with a random hash seed,
not the labelled one. The case counts above are unaffected (cases come from
`random.Random(seed)`). The differential was rerun with the seeds actually
applied (`python3 -P -s`, probe proof recorded) for 0, 15838, 23757 and random:
18,000 cases, 0 mismatches, identical counts. See
`reports/apex-closure/evidence/seldiff_hashseed_proof.txt`.

Harness sensitivity: 4/4 injected mutations detected (doc length 1,465 mismatches;
Kelvin sign 413; raw parameter bytes 1,363; kept-order output 2,147). The first
Kelvin run exposed a generator coverage gap, which was fixed and rerun. A 100-case
corpus (`internal/toolselect/testdata/pyref_corpus.jsonl.gz`) re-checks this on
every `go test`.

**Declared deviations (outside the equivalence scope):** duplicate or empty names and
non-strict-JSON parameters abstain (the reference would key by name or crash).
Multi-part user content is joined with spaces (the reference only saw strings).
Summation order is fixed (sorted terms); the reference used hash order, which is
nondeterministic at the ULP level. No case in 13,000 depended on that.

### Cost

Immutable per-(tenant, catalog) BM25 index (`Cache`, LRU, 256 entries / 64 MiB),
keyed by a keyed 128-bit `maphash`. A collision could only change shortlist quality,
never authorization. Tenants never share entries. See 05 for numbers.

## Native constrained generation

**Research mechanism:** vLLM 0.10.2 `extra_body={"guided_json": schema}`
(`json_constrained.py`; 0/24 vs 23/24 structural validity).

**Verified runtime contract (vLLM v0.10.2 `protocol.py`):** `response_format`
`json_schema` sets `guided_json`, which becomes `GuidedDecodingParams(json=…)`. The
`json` argument prefers `_get_guided_json_from_tool()` (tool_choice required or named)
over `guided_json`. `structured_outputs` does not exist in 0.10.2.

**Integration:** Baton forwards the client's `response_format` unchanged; on vLLM
0.10.2 that is the same native constraint. Baton never adds a constraint the client
did not request, makes no auxiliary model call and has no second transport. Added:

- Refusal instead of silent drop when the backend neither declares
  `structured_output` nor forwards the original bytes verbatim (422
  `unsupported_capability`).
- `generation.runtime: vllm-0.10` (operator-declared) refuses `response_format` with
  active tools, the combination 0.10.x cannot honor.
- The original schema is authoritative: `generation.response_format_validation`
  `off|observe|enforce` (default observe). Results are `valid`, `invalid`,
  `not_json` or `unverified` (the schema uses keywords Baton does not enforce).
  Enforce buffers streams, so no invalid byte reaches the client, and violations are
  never regenerated.
- In enforce mode only, a schema the validator cannot compile is 400
  `invalid_schema` before dispatch. Observe mode forwards it unchanged and
  reports `unsupported_schema`; it never rejects.
- **Breaking change:** a `response_format` request to a backend that can neither
  enforce nor receive it now gets 422 instead of silently losing the constraint.
  To migrate, declare `structured_output` only for backends that support it, or
  stop sending `response_format` to them.

Structural validity, semantic correctness and backend schema support are reported
separately. Mock tests show the parameters and enforcement work. They do not show
any quality gain; that needs live qualification (08).

## Provider tool-name translation (Gemini)

The rule (Gemini/Vertex FunctionDeclaration reference) is: start with a letter or `_`,
use `[A-Za-z0-9_.-]`, at most 64 characters. Mapping: valid names are unchanged;
otherwise `_e.` plus an escape (`-` becomes `--`, other bytes become `-xx`), with a
`_h.` + SHA-256 prefix past 64 characters. Reserved prefixes are always encoded, so
the mapping is injective. It is deterministic and catalog-independent, so it is stable
across turns, restoration, failover and restarts. All identities are translated:
declarations, history calls, tool results and `allowed_function_names`. Responses map
back in both stream and non-stream modes. Collisions are rejected before dispatch.
Other providers are not translated (their rules are not verified here).

## Specialized MASI and normalization

MASI is unchanged and remains mutually exclusive with `tool_catalog` (config
validation). The MASI abstention test now also exercises the structured-output
eligibility path.

Deterministic normalization (research M14a, `PythonLiteralJSON`) was **excluded**.
It rewrites the `content` argument of a `write_file` call whose path ends in `.json`
(Python literal to JSON). That means interpreting one tool's file semantics and changing
what the agent executes, so it belongs to the agent or executor, not to a gateway that
must preserve the authorized call. Baton's existing bounded, opt-in tool-argument
repair is unchanged.
