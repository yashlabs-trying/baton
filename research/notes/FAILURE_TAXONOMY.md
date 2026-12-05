# Failure Taxonomy

Purpose: a shared vocabulary for classifying agent-protocol failures so that baseline and
gateway measurements are comparable, and so that repair/recovery is bounded by category.
Each class records: trigger, observable symptom, detection method, whether Baton repairs
it, and the safety rule.

Legend for **Baton action**:
- `R0` pass through
- `R1` safe deterministic repair (structure only)
- `R2` alternative parsing of the same bytes
- `R3` regeneration with stronger constraints (only before commitment)
- `R4` regeneration under a pinned compatibility policy (only before commitment)
- `R5` explicit failure / authorized fallback
- `OBS` observe/metric only, never mutate

---

## A. Stream and transport failures

| ID | Class | Trigger | Symptom | Detection | Baton action |
|---|---|---|---|---|---|
| A1 | Fragmented marker | `<tool_call>` split across SSE chunks | partial tag leaked as text, or call missed | partial-marker overlap state machine | R0 (hold back overlap) |
| A2 | Split UTF-8 | multi-byte rune split across chunks | replacement chars / invalid JSON string | incremental UTF-8 validator | R0 (buffer until valid) |
| A3 | SSE framing error | missing `data:` prefix, bad JSON envelope, duplicate `[DONE]` | client parse error | strict SSE decoder with typed errors | R5 (typed protocol error) |
| A4 | Backend disconnect pre-commit | TCP reset before any content committed | no response | lifecycle state = buffering | R3/R4 within budget |
| A5 | Backend disconnect post-commit | reset after text/tool bytes delivered | truncated answer, unknown tool state | lifecycle = committed/delivered | R5 + `uncertain_delivery=true`; never silent retry |
| A6 | Client disconnect | agent cancels | wasted backend work | context cancellation | propagate cancel; record |
| A7 | Upstream timeout | backend stalls | no TTFT / stalled decode | deadline + stall detector | cancel, then R3/R4 if uncommitted |
| A8 | Backpressure | slow client, fast backend | memory growth | bounded channel + buffer caps | block reader (bounded), then R5 |
| A9 | Retry amplification | repeated retries across layers | backend load spike | per-request and per-session retry ledger | hard budget; no post-commit retry |

## B. Structural output failures (syntax)

| ID | Class | Trigger | Symptom | Detection | Baton action |
|---|---|---|---|---|---|
| B1 | Truncated JSON | max_tokens/finish=length mid-arguments | `{"path": "src/ma` | JSON scanner incomplete at EOF | R1 only if closers-only pending; else R3/R5 |
| B2 | Missing closing tag | `<tool_call>...</tool_call` cut | call not closed | marker state at EOF | treat block as complete only if JSON complete; else R3/R5 |
| B3 | Unbalanced delimiters | `{"a": [1,2}` | parse failure | stack scanner | R5 (no guessing) |
| B4 | Duplicate JSON keys | `{"path":"a","path":"b"}` | ambiguous argument | scanner key-set per object | **reject** (R5); never last-wins |
| B5 | Raw control char in string | literal newline in `content` | invalid JSON | string-state scanner | R1 escape (value-preserving) |
| B6 | Trailing comma | `{"a":1,}` | invalid JSON | tokenizer lookahead | R1 remove (structural) |
| B7 | BOM / surrounding whitespace | leading UTF-8 BOM | parse failure | byte prelude check | R1 strip BOM, trim |
| B8 | Ambiguous nesting depth | 10k nested arrays | CPU/memory DoS | depth cap (default 128) | R5 (resource-limit error) |
| B9 | Non-finite number | `NaN`, `Infinity` | invalid JSON / schema type | literal scanner | **reject** (R5) |
| B10 | Invalid escape | `"\x"` | parse failure | string scanner | R5 (not unambiguous) |

## C. Structural output failures (tool envelope)

| ID | Class | Trigger | Symptom | Detection | Baton action |
|---|---|---|---|---|---|
| C1 | Unknown tool name | model invents/renames tool | upstream silently drops (SGLang) or client errors | name lookup against request tools | R5 typed `unknown_tool`; never substitute |
| C2 | Missing `name` | envelope has only arguments | no call | envelope validation | R5 |
| C3 | Missing arguments | `{"name":"edit"}` | tool invoked with empty args | envelope + schema `required` | R5 (never synthesize) |
| C4 | Arguments as JSON string | `"arguments":"{\"path\":\"a\"}"` | double-encoded | envelope type check | R2 decode once (unambiguous); record |
| C5 | `parameters` vs `arguments` | model uses other key | one parser asserts, one supports both | envelope key set | R2 accept documented synonym |
| C6 | Multiple envelopes / arrays | `[{...},{...}]` or repeated blocks | parallel calls | block scanner | R0 if all valid; partial batch allowed |
| C7 | Partial parallel batch | 2nd call truncated | first call valid, second invalid | per-call state | commit nothing in strict mode; optionally emit valid subset only with explicit policy |
| C8 | Mixed text + calls | prose then tool calls | text lost or duplicated | block boundaries | R0 (text streamed, calls buffered) |
| C9 | Tool call inside code fence | ```json ...``` | false positive | profile syntax + allowlist | R5 or ignore by policy; never guess |

## D. Semantic/schema failures

| ID | Class | Trigger | Symptom | Detection | Baton action |
|---|---|---|---|---|---|
| D1 | Required property missing | `{"path":"a"}` vs required `content` | tool errors downstream | schema validation | R5 (`schema_required`) |
| D2 | Wrong type | `"timeout": "30"` | tool crash | schema validation | type coercion only if profile explicitly authorizes (R1); default R5 |
| D3 | Enum violation | unknown value | tool crash | schema validation | R5 |
| D4 | Additional property | hallucinated field | silent ignore by tool | schema validation | R5 in strict mode (`schema_additional`) |
| D5 | Pattern/format violation | bad date/time | tool crash | schema validation | R5 |
| D6 | Ambiguous intent | model asks for `delete` on `/` | valid schema, wrong task | not detectable by schema | **never "repair"**; observe only |
| D7 | Duplicate identical calls | retry loop | wasted turns | session signature comparison | OBS signal only; never suppress |

## E. Reasoning / content separation failures

| ID | Class | Trigger | Symptom | Detection | Baton action |
|---|---|---|---|---|---|
| E1 | Field name drift | `reasoning_content` vs `reasoning` | agent sees empty reasoning | protocol capability negotiation | translate per requested protocol; never drop silently |
| E2 | Mixed reasoning/content in one delta | model emits both | client `if/else` drops content | delta inspection | split only when backend provides unambiguous markers; else R5? (Phase 1: pass through + OBS) |
| E3 | Unclosed think block | `...` truncated | reasoning leaks into content | profile reasoning syntax | R5/OBS (no invented closure) |

## F. Session and agent-loop failures

| ID | Class | Trigger | Symptom | Detection | Baton action |
|---|---|---|---|---|---|
| F1 | Identical repeated call | agent retries same tool+args | loop, budget burn | signature hash in session | OBS; budget counters only with explicit policy |
| F2 | Oscillation | A→B→A→B | no progress | turn graph | OBS |
| F3 | Retry storm | agent retries on 5xx | cost spike | session retry ledger | enforce gateway retry budget only |
| F4 | Context overflow | prompt + tools > model | HTTP 400 | profile context limit + tokenizer count (if available) | R5 with explicit `context_length_exceeded` |
| F5 | Cache-hostile turn | history rewritten | APC miss | rendered-prefix fingerprint | OBS + warn; never rewrite prompts for cache |

## G. Gateway-induced failures we must prevent

| ID | Class | Trigger | Prevention |
|---|---|---|---|
| G1 | Invented arguments | repair "fills gaps" | repair allowlist + schema revalidation + evidence ledger |
| G2 | Intent substitution | fallback to a different tool | no tool substitution, ever |
| G3 | Post-commit regeneration | retry after SSE bytes delivered | lifecycle gate; `committed` is terminal for regeneration |
| G4 | Silent degradation | unsupported feature ignored | capability negotiation; typed errors |
| G5 | Duplicate call IDs | regeneration reuses IDs incorrectly | new IDs on regeneration; stable IDs only when backend supports |
| G6 | Cross-tenant leakage | shared cache/session keys | tenant-scoped cache/session namespaces |
| G7 | Memory blowup | unbounded buffering | per-request byte caps + depth caps + tool-call caps |
| G8 | Parser CPU DoS | pathological nesting/escapes | linear scanner + caps + fuzz tests |
| G9 | Retry amplification | gateway + client retries stack | single gateway retry budget, `Retry-After`, idempotency hints |
| G10 | False repair claim | repaired call is semantically wrong | repairs are structural only; semantic correctness remains untrusted |

---

## Mapping upstream evidence to classes

| Evidence | Class |
|---|---|
| vLLM #69331 pythonic truncation (`{"city": "Paris`) | B1, C7 |
| vLLM #45256 qwen3_coder missing `}` | B1/B2 |
| vLLM #53739 open PR: flush cannot extend streamed args | B1, A5 |
| vLLM hermes parser swallows exceptions (`hermes_tool_parser.py:272`) | A3/B-class silent |
| vLLM `tools_streamed` → `finish_reason=tool_calls` (`serving.py:769`) | B1 + false success signal |
| vLLM no request-schema validation in chat serving | D1-D5 |
| SGLang unknown tool skip (`base_format_detector.py:85`) | C1 (silent) |
| SGLang assert both `parameters`+`arguments` (`:231`) | C5 |
| SGLang #50131 truncated→`{}` | B1 + invented defaults (D1) |
| SGLang #52878 duplicate keys streaming | B4 |
| SGLang #46293 overwrite current call | C6/C7 |
| SGLang #35692 Anthropic `tool_reference` 500 loop | E1/protocol translation |
| SGLang #45077 unbounded grammar cache | G7 |
| LiteLLM #54358 open glued-args salvage | B1/B3 |
| LiteLLM #39431 buffered `message_start` | A8/TTFT |
| llm-d single pool/EPP limitation | not a parser issue |
| XGrammar #54003 compile timeout | G7/backend resource |

## Non-goals

- Detecting whether a schema-valid call is the *right* action for the task. That requires
  task-level verification, which Baton treats as an external, independent signal.
- Exactly-once tool execution. Baton can report `uncertain_delivery`; it cannot make an
  external executor idempotent.
