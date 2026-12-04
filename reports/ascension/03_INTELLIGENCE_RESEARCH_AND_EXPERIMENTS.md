# Operation Ascension — Priority One: intelligence research and experiments

No GPU or hosted model was used. "Live" results below are explicitly absent;
every number is from deterministic, replay or production-binary experiments
whose method is stated next to it.

## 1. Escape repair (ASC-005)

### 1.1 Failure signature

- **Model/runtime:** Qwen2.5-7B-Instruct-AWQ, vLLM 0.34.0, Hermes tool parser,
  temperature 0 (championship A40 and RTX 2000 Ada pods). Not observed on any
  other model (none was run on these tasks).
- **Shape:** a `write_file` call whose `content` argument is a whole multi-line
  file on one line, with the two characters `\` `n` where line breaks belong:
  `{"path": "q2_create_001.py", "content": "def q2_create_001():\\n    return 155"}`.
  The value decodes to a single line containing a literal backslash-n; Python
  rejects it (`SyntaxError: unexpected character after line continuation`).
- **Where it lives:** a gateway-visible tool argument (the model's tool call),
  not an external artifact. Baton sees it before the agent executes it; it
  never touches the file system.
- **Authorization:** the original contract (`content: string`) does not
  authorize normalization; the transformation is therefore opt-in
  (`reliability.tool_argument_repair`, explicit tool and field allowlist),
  i.e. a Class B authorized transformation, reported in `X-Baton-Repairs`.

### 1.2 The shipped repair was unsafe

The existing opt-in correction rewrote `\n`, `\t`, `\r` in any allowlisted
field unless another escape was present. Measured with ground truth:

| Corpus | Correct repair | Missed | **False repair** | Repaired to wrong content |
|---|---:|---:|---:|---:|
| Development, 31 hand-built cases (8 failure signatures, 23 intentional escapes) | 8 | 0 | **15** | 0 |
| Held-out, 1,350 cases built from real Python/Go/JS sources | 401 | 35 | **394** | 14 |

False repairs included single-line programs with intended string escapes
(`print("a\nb")`), JSON files whose string values contain `\n`, regexes,
Windows paths (`C:\new\table.txt`), Markdown documentation, shell `echo -e`,
and **14 real multi-line source files that were changed**.

### 1.3 New eligibility rules

The correction now applies only when the value: has no real line break; has
no escape other than `\n` `\t` `\r` and no doubled backslash; has no escape
inside a quoted region (`'…'`, `"…"`, `` `…` ``); does not look like a Windows
path or a regular expression; and, when configured, targets an allowed file
extension (`path_field`, `extensions`). It never guesses intent: everything
outside the narrow signature abstains.

| Corpus | Correct repair | Missed | **False repair** | Wrong content |
|---|---:|---:|---:|---:|
| Development (31) | 8 | 0 | **1** | 0 |
| Development, extension gate on | 8 | 0 | **0** | 0 |
| Held-out (1,350) | 271 | 179 | **10** | 0 |

- The one development false repair is a single unquoted prose line
  (`Newlines are written as \n in C.`); the extension gate removes it.
- Held-out false repairs: 10 of 450 **single real source lines** that
  contain an intentional escape in a comment or prose (2.2%); **0 of 450 real
  multi-line files**.
- Misses are abstentions (e.g. files with docstrings or quotes spanning the
  collapsed lines, files that also contain backslashes). A miss leaves the
  model's output unchanged; it never corrupts it.
- Recorded championship calls: all 29 failing calls are still repaired; 0 of
  70 calls in successful tasks change.
- Fresh controls (10 frozen tasks, `tools/ascension/harness/fresh_controls10.json`,
  sha256 `70dd9005…`): reference solutions are never changed; collapsed
  versions that also contain intentional escapes abstain; plain collapsed
  versions are repaired to exactly the reference.

Residual risk, stated plainly: a one-line file whose only `\n` is an
unquoted prose or comment mention can still be rewritten. Use the extension
gate to exclude prose files.

### 1.4 Production-path replay (not live)

The real Baton binary, the championship agent loop, tool executor and
bubblewrap-sandboxed verifier were run against an upstream that replays the
recorded model turns (`replay_upstream.py`, recording = RTX Direct
trajectories; 236 requests, 0 unmatched).

| Arm | Success | Repair activations |
|---|---:|---|
| A Direct | 8/20 | — |
| C Baton transparent | 8/20 | — |
| D Baton + repair (new rules) | **12/20** | exactly `create_001–004` (`X-Baton-Repairs: double_escaped_string_breaks`) |
| E Direct + same repair client-side | **12/20** | exactly `create_001–004` |

D = E shows the effect belongs to the mechanism, not to Baton otherwise.
Limitation: a replayed model cannot react to the repaired turn, so later-turn
divergence is not simulated. **Live confirmation is still required (§6).**

The replay also exposed a harness defect: the championship runner read a
private OpenAI-SDK attribute that does not exist, so it never captured any
Baton response header (`usage_sources` were all "unknown"). Fixed in the
copied harness (`with_raw_response`).

## 2. The other eight failures (ASC-011)

Evidence: `evidence/remaining_failures_analysis.json`.

| Tasks | Mechanism | What Baton can observe | Class | Action |
|---|---|---|---|---|
| config 081–084 | model overwrote the file without reading it and dropped `name` | that no read preceded the write; **not** the file's content | C (executor) | none in the gateway |
| data 096, 098 | arithmetic error after a correct read | nothing checkable without inventing values | model capability | none |
| sequential 126, 127 | `read_file` and `write_file` in the **same** response, so the write cannot use the read; then repeated identical reads until the budget ends | tool names per response; repeated identical calls | B | hypothesis H-RW, below |

**H-RW.** In all 7 recorded arms, every response that combined a read and a
write (15 responses) belonged to a failed task, while write+write responses
(14) belonged to passing tasks. vLLM keeps only the first tool call when a
request sets `parallel_tool_calls: false` (`maybe_filter_parallel_tool_calls`
in vLLM's serving utils), which would deliver the read alone and let the
write see its result. Cost: parallel tasks need extra turns. Baton forwards
`parallel_tool_calls` already. Prepared as live arm F
(`--no-parallel-tool-calls`); **nothing promoted**. Earlier rejected ideas
(completion nudges) were not repeated.

## 3. Frozen tool-catalog policy requalification (ASC-012)

Policy `round2_large_catalog_lexical_prune_v1` (BM25, k=8, core, sticky,
restore) through the **production binary** to a capture upstream, on an
independent public dataset: **BFCL v4** (gorilla `6ea5797`; `multiple`,
`parallel_multiple`, `live_multiple`, `live_parallel_multiple`; 1,477
queries; BFCL ground truth as required tools). Catalogs = the query's own
candidates + deterministic random distractors from the 1,024 unique BFCL
functions. Tool-block tokens counted with the Qwen2.5 tokenizer.

| Catalog size | All required tools reach the model | single-tool queries | multi-tool queries | Tool-token reduction |
|---:|---:|---:|---:|---:|
| 20 | 98.2% | 98.3% | 97.6% | 51.8% |
| 100 | 95.5% | 96.1% | 91.8% | 90.3% |
| 500 | 90.4% | 91.8% | 81.6% | 98.1% |
| 1,000 | 86.4% | 88.4% | 73.9% | 99.0% |

k sweep (stride-2 sample, sizes 20 and 500): at 500 tools, k=4 keeps all
required tools for 84.1% (multi-tool 64.3%), k=8 90.4% (81.6%), k=16 93.6%
(88.9%) while still removing 96.2% of tool tokens.

Mechanics verified at binary level (`evidence/tool_catalog_mechanics_binary.json`):
turn-2 subset identical (sticky, stateless); a history call to a hidden
tool restores the full catalog; the core tool is always present; a named
`tool_choice` and catalogs below `min_tools` abstain.

Reading: the policy is strong on single-tool selection in moderate
catalogs and weak exactly where the historical "difficult cohort" was weak:
**multi-tool tasks in large catalogs** (1 in 4 lose a required tool at
1,000). This is a necessary-condition measurement (the tool is available),
not task success. Hypothesis for live testing: k=16 for catalogs ≥ 500.
The frozen policy is **not** changed without live task evidence.

## 4. Hypothesis registry (this phase)

| ID | Hypothesis | Screen | Status |
|---|---|---|---|
| H-ESC | Narrow double-escape repair fixes the 4 create failures without corrupting intentional escapes | corpus + held-out + replay | EXPERIMENTAL (needs live) |
| H-RW | `parallel_tool_calls=false` fixes read-then-write-in-one-turn failures | 15/15 co-occurrence in recordings | EXPERIMENTAL (needs live) |
| H-K16 | k=16 is a better trade-off than k=8 for ≥500-tool catalogs | BFCL recall | EXPERIMENTAL (needs live) |
| H-COERCE | R3 type coercion | unit tests only; no championship failure is a type case | EXPERIMENTAL |
