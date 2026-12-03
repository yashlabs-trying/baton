# 12 — Experimental harness

**Status:** built and self-tested with a scripted mock. It has not been run against a real model.

## Components (`tools/intelligence_lab/`)

| Component | File | Notes |
|---|---|---|
| Arms / adapters | `lab/adapters.py` | One OpenAI-compatible client for Direct, LiteLLM and Baton (base URL only differs), `max_retries=0`. `MockAdapter` is used for self-tests only. |
| Intervention registry | `lab/interventions.py` | 13 interventions with request, response and episode hooks. Every hook logs its edits, and client requests are deep-copied (unit-tested). |
| Common secure tool executor | `lab/executor.py` | Wraps the 13.7 runner executor: path confinement, Bubblewrap `run_python`, table tools. Adds the `write_json` and `actionable_errors` flags and purges bytecode (report 01 §5). |
| Independent verifier | `lab/executor.verify` | Depends only on the task and the final workspace |
| Episode runner and request capture | `lab/episode.py` | SHA-256 of the client request and the effective request, edit lists, per-attempt usage including `cached_tokens`, tool outputs, verified outcome. Transport errors end the episode and are never retried. |
| Resource-budget controller | `lab/budget.py` | Refuses any non-mock endpoint unless an authorization file names it. Enforces call, token and INR ceilings before each attempt (worst case: the full `max_tokens`). Refuses hosted models without a price. |
| Paired analysis | `lab/analysis.py` | Newcombe paired CI, exact McNemar, Holm, non-inferiority, cluster-bootstrap tokens per success |
| Partitions | `lab/tasks_gen.py`, `run_lab.py partitions` | 7 families. S, R and H use disjoint templates. Every task is validated. H is sealed. |
| Exact tokens | `qwen_tokens.py`, `calibrate_captures.py` | 347/347 exact |
| Offline experiments | `offline_experiments.py` | OX01–OX12 |
| Plans | `plans/stage_b_qwen_local.json`, `plans/authorization.TEMPLATE.json` | |

## Self-test (`evidence/harness_selftest/`; evidence class `harness_selftest`, NOT intelligence evidence)

The scripted policy reproduces three historical behaviours:
- writing a Python literal;
- stopping before the write;
- reading a nonexistent file.

| Case | Without intervention | With intervention |
|---|---|---|
| Python-literal JSON (S_ja00) | fail | pass (`python_literal_json`) |
| Premature stop (S_tc00) | fail | pass (`completion_contract`, +2 attempts) |
| Wrong file name (S_er00) | fail | pass (`actionable_errors`) |
| Large catalog (S_lc00) | — | pruning edits recorded |

**Further checks, all passing:**
- an unauthorized endpoint is refused;
- the call ceiling is enforced;
- Newcombe coverage is 95.7%;
- 6 unit tests (`tests/test_lab.py`) pass.

**What the self-test proves.** These cases only show that each code path works. The mock was written to exhibit each failure, so the passes say nothing about models.

## Defect found and fixed during construction

**The defect.** The authorization template had a future expiry date and listed the local endpoints, so it was accepted as valid. A test run with the unedited template made 784 connection attempts to `127.0.0.1:18000-18003`.
- Nothing was listening on those ports, so every attempt was refused: no inference ran and nothing was spent.

**The fix.**
- An authorization now needs a non-placeholder `authorized_by` and the exact confirmation string `"I authorize this resource use"`.
- The template's expiry field is now a placeholder.
- The template is now refused (verified).

## Reproduction commands

```
python3 -I tools/intelligence_lab/calibrate_captures.py 'reports/phase12-ultimate5h/evidence/gpu_captures/*.jsonl' OUT.json
python3 -I tools/intelligence_lab/taxonomy.py reports reports/intelligence-lab/evidence/historical_failure_forensics.jsonl reports/intelligence-lab/evidence/taxonomy_summary.json
python3 -I tools/intelligence_lab/offline_experiments.py reports/intelligence-lab/evidence
python3 -I tools/intelligence_lab/hypotheses.py reports/intelligence-lab/evidence
python3 -I tools/intelligence_lab/run_lab.py partitions reports/intelligence-lab/evidence SEALED_DIR   # new secret seed -> new commitment
python3 -I tools/intelligence_lab/run_lab.py selftest OUT_DIR
python3 -I tools/intelligence_lab/tests/test_lab.py
python3 -I tools/intelligence_lab/resource_estimate.py reports/intelligence-lab/evidence
# live, only with authorization:
python3 -I tools/intelligence_lab/run_lab.py run --auth AUTH.json --plan tools/intelligence_lab/plans/stage_b_qwen_local.json OUT_DIR
python3 -I tools/intelligence_lab/run_lab.py analyze OUT_DIR
```

**Runtime requirements:**
- Python 3.13 with `tiktoken`, `jinja2` and `openai`;
- `bwrap` and `prlimit`.

**Re-running the partition command** regenerates the holdout with a new secret seed and a new commitment. The committed holdout is the delivered sealed file.
