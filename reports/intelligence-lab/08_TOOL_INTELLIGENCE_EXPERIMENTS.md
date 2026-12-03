# 08 — Tool intelligence experiments (T1–T10)

**Status:** offline cost results complete; tool-selection quality is **PENDING LIVE**. Catalog source: 1,000 real Composio schemas recorded in Phase 12.

## OX02: prompt tokens vs catalog size

The catalog is the 4 core tools plus random Composio tools, 5 draws per size.

| Catalog size | Mean prompt tokens per call | Range |
|---:|---:|---|
| 4 (core) | 401 | — |
| 5 | 671 | 474–932 |
| 10 | 2,114 | 1,953–2,328 |
| 25 | 6,303 | 4,962–8,162 |
| 50 | 12,500 | 11,584–13,742 |
| 100 | 28,804 | 25,753–33,389 |
| 150 | 42,840 | 38,330–47,683 |
| 200 | 59,062 | 55,183–61,706 |
| 250 | 78,622 | 74,075–84,043 |

- A Composio tool costs a mean **288 tokens** to render (OX02). Its JSON alone averages 320 tokens (OX11).
- **Feasibility (OX11):** with a 1,200-token output budget, at most **84** Composio tools fit Qwen2.5-7B's 32,768-token window.
  - Removing the non-semantic `title` and `examples` annotations raises that to **104**. These annotations are 16% of schema tokens.
  - Above about 100 tools, subsetting is required for the request to run at all (T7a, O06).

## OX03: episode prompt tokens at 3.85 calls per episode

| Catalog | Full | Oracle subset (T2) | Deferred discovery (T6a, +1 call) |
|---:|---:|---:|---:|
| 5 | 2,582 | 1,544 (−40%) | 6,292 (**+144%**) |
| 10 | 8,138 | 1,544 (−81%) | 6,292 (−23%) |
| 25 | 24,267 | 1,544 (−94%) | 6,292 (−74%) |
| 100 | 110,897 | 1,544 (−99%) | 6,292 (−94%) |
| 250 | 302,695 | 1,544 (−99.5%) | 6,292 (−98%) |

- The oracle is an upper bound, not a deployable mechanism.
- Deferred discovery pays off only above about 10 tools. It also adds one physical model call, and the agent sees it (Level 3) unless the gateway emulates it (T6b).

## Prefix stability (OX05, O12)

- Over 27 reconstructed Direct trajectories, 67.7% of prompt tokens are block-reusable (vLLM block 16) when the tool order is stable.
- Only **7.5%** are reusable when the tools are shuffled on every request.
- Any pruning must therefore pick its subset once per episode and keep it (sticky). The lab's `lexical_prune` does this, and a unit test checks it.
- How often real clients actually reorder tools is unknown. This number is the cost of that defect, not a measured saving.

## Live experiments planned (`lc` family: 20 or 60 tools in S and R; 20, 40, 60 or 80 in H)

| Condition | Hypotheses | Level |
|---|---|---|
| full catalog (A_direct) | T1 | — |
| `oracle_subset` | T2 (upper bound) | not deployable |
| `lexical_prune` k=8, sticky | T4a, T8a, O12 | 2 |
| `lexical_prune` k=8 with restore | T4b | 2 (extra call when triggered) |
| `compact_schemas` | G4b, O17 | 2 |

**Safety (§17):**
- Pruning never adds tools.
- It always keeps the core tools and any tool already called.
- Restore re-issues the request with the full catalog when the model names a pruned tool. A wrong pruning decision therefore costs one call, not the task.
