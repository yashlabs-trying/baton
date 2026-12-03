# 16 — Research discoveries

**Status:** these are offline and descriptive discoveries. **None is an intelligence improvement.** File: `evidence/research_discoveries.json`.

| ID | Discovery | Type | Strength |
|---|---|---|---|
| D1 | Content serialized inside a JSON string argument is Qwen2.5-7B's dominant failure surface. Doubled escapes (422) plus Python-literal JSON (≥ 59) make up about half of the 956 historical failures. The share is inflated by escape-probing suites. | Historical, descriptive | Strong as description; causal test pending (G6b, M14a, O02) |
| D2 | 12 of 18 fresh non-JSON artifacts were the *correct* value written as a Python literal, in every arm. The model avoids `\"` escapes by using single quotes, with no `run_python` repr involved. | Offline counterfactual | Upper bound of +3/27 per arm |
| D3 | Qwen2.5 template + tokenizer with all 22 added tokens reproduce vLLM prompt usage **exactly (347/347)**. `<tool_call>` and `</tool_call>` are single tokens. | Exact measurement | Strong |
| D4 | Observation masking conflicts with prefix caching. On short-observation tasks it cut prompt tokens 1.4% but raised uncached tokens 18.4%. | Exact token arithmetic (lower bound) | Strong for these tasks; long-observation tasks differ |
| D5 | With real Composio schemas, at most about 84 tools fit Qwen2.5-7B's 32K window (104 after removing title and examples). Beyond that, subsetting is a feasibility requirement. | Exact measurement | Strong |
| D6 | Non-semantic `title`/`examples` annotations are 16% of Composio schema tokens. | Exact measurement | Strong (cost only) |
| D7 | Per-request tool reordering would cut the reusable prefix from 67.7% to 7.5%. Pruning must therefore be sticky. | Exact upper bound | Strong as a bound; real-client frequency unknown |
| D8 | A one-shot completion continuation lowers tokens per verified success if it rescues ≥ about 13% of triggered episodes. | Offline economics | Model-based estimate |
| D9 | Harness defect: `python -I` ignores `PYTHONDONTWRITEBYTECODE`, so stale bytecode can fail a correct fix. | Reproduced | Fixed in the lab executor |
| D10 | Default stale replay could execute one inference twice. | Reproduced | Fixed (`9846f62`) |

The most promising *live* tests these discoveries point to:
- `python_literal_json` / `typed_json_tool` on JSON-artifact families (D1, D2);
- sticky lexical pruning on large catalogs (D5–D7);
- the completion contract on lookup and data tasks (D8).
