"""Hypothesis registry (Stage A). Builds hypothesis_registry.json and intervention_rankings.json.

Scoring (preregistered, offline): priority = value * evidence * feasibility / cost, each 1-5.
  value       - size of the historical failure/expenditure class the mechanism targets
  evidence    - 1 speculative, 2 literature only, 3 historical traces, 4 offline counterfactual, 5 exact offline measurement
  feasibility - 5 transparent, 4 authorized request transform, 3 needs client-declared contract, 2 agent changes, 1 runtime changes
  cost        - live inference needed to screen it (1 cheap .. 5 expensive)
offline_verdict:
  ADVANCE            - screen live in Stage B
  ADVANCE_LOW        - screen only if budget remains
  MEASURE_ONLY       - computational effect already exact offline; quality effect needs a non-inferiority run
  ELIMINATED_UNSAFE  - violates contract/safety constraints for the gateway
  ELIMINATED_SCOPE   - needs runtime/agent changes or forbidden dependencies (mandatory extra LLM, multi-replica)
  ELIMINATED_EVIDENCE- historical/offline evidence shows no target or a negative result already
classification uses only the spec's labels; anything not yet run live is UNTESTED_LIVE.
"""
import json
import sys
from pathlib import Path

H = []


def h(id, family, title, mechanism, origin, level, target, value, evidence, feas, cost, verdict,
      offline=None, extra_inference=False, contract="preserved", risk="", classification="UNTESTED_LIVE"):
    H.append(dict(id=id, family=family, title=title, mechanism=mechanism, origin=origin, level=level,
                  target=target, scores=dict(value=value, evidence=evidence, feasibility=feas, cost=cost),
                  priority=round(value * evidence * feas / cost, 2), offline_verdict=verdict,
                  offline_evidence=offline or [], requires_additional_inference=extra_inference,
                  execution_contract=contract, risk=risk, classification=classification))


O = "ORIGINAL (this lab)"

# ------------------------------------------------------------------ generation (G) + §14
h("G1a", "G", "Required properties first in tool schemas", "Reorder properties so required fields are generated first", "Sclar 2024 (format sensitivity)", 2,
  "missing required fields (rare in corpus)", 1, 2, 4, 2, "ADVANCE_LOW", ["OX04: 0 token cost"], contract="semantics preserved; representation changed")
h("G1b", "G", "Scalar properties before nested", "Reorder so scalars precede objects/arrays", "Sclar 2024", 2, "argument errors", 1, 1, 4, 2, "ADVANCE_LOW")
h("G2a", "G", "Stable deterministic tool order", "Canonical tool order per catalog (no per-request shuffles)", "PagedAttention/SGLang prefix reuse", 2,
  "prefix-cache misses from client order instability", 3, 5, 4, 1, "MEASURE_ONLY", ["OX05: reuse 67.7% stable vs 7.5% shuffled (upper bound)"])
h("G2b", "G", "Relevance-ordered tools", "Most relevant tools first", "Lost in the Middle", 2, "selection errors in large catalogs", 2, 2, 4, 3, "ADVANCE_LOW")
h("G3a", "G", "Strip root additionalProperties:false in model view (validate on return)", "Model sees relaxed schema; gateway validates original", "Phase 9 LiteLLM parity; MASI schema half", 1,
  "token cost; schema-induced refusals", 2, 5, 5, 1, "MEASURE_ONLY", ["OX04: -20 tokens/request with 4 tools"], contract="original validated on return")
h("G3b", "G", "Enum/nullable normalization", "Rewrite anyOf-null to nullable forms the template renders compactly", "JSONSchemaBench", 2, "schema-feature coverage gaps", 1, 2, 4, 2, "ADVANCE_LOW")
h("G4a", "G", "Concise tool descriptions", "Shorten redundant description text (authorized)", "Less-is-More; Anthropic tool docs", 2, "token cost", 2, 4, 4, 2, "MEASURE_ONLY", ["OX04: removing all descriptions -49 tokens"], contract="authorized description edits only")
h("G4b", "G", "Composio schema compaction (drop title/examples)", "Remove non-semantic JSON-Schema annotations before rendering", O, 2, "catalog token cost; context overflow", 4, 5, 4, 1, "ADVANCE",
  ["OX11: exact saving on real Composio schemas"], contract="non-semantic annotations only")
h("G5a", "G", "Arguments rendered as objects, not strings", "Ensure history tool-call arguments are parsed objects for the template", "Qwen2.5 template source", 1, "history double-encoding", 2, 5, 5, 1, "MEASURE_ONLY",
  ["calibration: vLLM already parses arguments (347/347 exact with object rendering)"], classification="NO MEASURABLE BENEFIT")
h("G6a", "G", "Grammar-constrained tool arguments (auto tool choice)", "xgrammar-constrained JSON when the model opens <tool_call>", "XGrammar; DOMINO; Tam 2024", 2,
  "malformed tool-call JSON", 2, 2, 2, 3, "ADVANCE_LOW", risk="DOMINO token misalignment; cannot fix string-content errors")
h("G6b", "G", "Typed artifact field closes the constraint gap", "JSON artifacts emitted as an object-typed argument so tool-call grammar covers them", O, 3,
  "Python-literal JSON artifacts (59 historical)", 5, 4, 2, 2, "ADVANCE", ["OX07: 12/18 fresh non-JSON artifacts are semantically correct Python literals"], contract="client must implement write_json")
h("G7a", "G", "MASI recover mode (generation relaxed, validation strict)", "Repair double-escaped free-text arguments only on signature", "Phase 13.7", 1,
  "double-escaped code (422 historical)", 5, 4, 5, 2, "ADVANCE", ["offline estimate >= always-on in all partitions (13.7)"])
h("G7b", "G", "MASI always-on", "Unconditional relaxation", "Phase 12/13", 1, "double-escaped code", 3, 4, 5, 2, "ELIMINATED_EVIDENCE",
  ["13.6 fresh: 7/27 vs Direct 10/27 (McNemar p=0.375)"], classification="NO MEASURABLE BENEFIT")
h("G8a", "G", "Reasoning-budget configuration", "Vary thinking budget on models that support it", "Snell 2024", 2, "reasoning-limited failures", 2, 2, 3, 4, "ADVANCE_LOW",
  extra_inference=True, contract="never silently changed in production")
h("G9a", "G", "Client-declared output contract", "Client declares artifact schema; gateway validates final artifact", "MAST (specification failures)", 3, "invalid final artifacts", 4, 3, 3, 2, "ADVANCE")
h("G10a", "G", "Interaction: MASI recover x typed artifact", "Check the two do not interfere", "spec G10", 3, "interaction regressions", 2, 1, 3, 2, "ADVANCE_LOW")
h("M14a", "G", "Python-literal JSON normalization for *.json writes", "If write_file targets *.json, content fails JSON but parses as a lossless Python literal (dict/list/str/num/bool/None), rewrite to JSON", O, 2,
  "Python-literal JSON artifacts (59 historical)", 5, 4, 4, 1, "ADVANCE", ["OX07: 12/18 would pass verifier"], contract="rewrites model-generated arguments: authorization required",
  risk="tuples/sets/bytes are lossy and must abstain")
h("M14b", "G", "Explicit JSON output reminder in write_file description", "Tool description says content must be valid JSON for .json paths", O, 2, "Python-literal artifacts", 4, 3, 4, 2, "ADVANCE")

# ------------------------------------------------------------------ tool (T)
h("T1", "T", "Full catalog baseline", "Reference arm", "spec", 1, "-", 0, 5, 5, 1, "MEASURE_ONLY", ["OX02: 287.9 tokens/Composio tool; >~110 tools exceed 32K context"], classification="UNTESTED_LIVE")
h("T2", "T", "Oracle catalog subset (upper bound)", "Only the tools the task needs", "Less-is-More", 2, "catalog cost + selection errors", 5, 5, 2, 2, "ADVANCE",
  ["OX03: 40-99.5% fewer prompt tokens per episode at 5-250 tools"], contract="upper bound only; not deployable")
h("T3", "T", "Client-authorized subset (allowlist header)", "Client names the subset per request", "spec T3", 2, "catalog cost", 4, 4, 3, 1, "MEASURE_ONLY", ["OX03"])
h("T4a", "T", "Lexical relevance pruning (BM25 over name/description/params)", "Keep top-k tools by lexical match with the latest user turn, plus tools already used", "Less-is-More; Gorilla", 2,
  "catalog cost; selection errors", 5, 4, 4, 2, "ADVANCE", ["OX02/OX03"], risk="pruning a needed tool → must restore on unknown-tool call")
h("T4b", "T", "Pruning with safe restore", "If the model calls a pruned tool name, re-issue with full catalog (one extra call, bounded)", O, 2, "pruning false negatives", 4, 2, 4, 2, "ADVANCE", extra_inference=True)
h("T5", "T", "Dependency expansion", "Add tools that consume outputs of selected tools", "spec T5", 2, "multi-step pruning misses", 2, 1, 4, 2, "ADVANCE_LOW")
h("T6a", "T", "Deferred discovery (search_tools) in client", "Agent loads tools on demand", "Anthropic tool search", 3, "catalog cost", 4, 4, 2, 3, "ADVANCE", ["OX03: break-even at ~10 tools, 94% saving at 100"], extra_inference=True)
h("T6b", "T", "Gateway-emulated deferred discovery", "Gateway answers search_tools internally and re-asks the model", O, 2, "catalog cost without client change", 4, 3, 3, 3, "ADVANCE_LOW", extra_inference=True,
  contract="adds hidden physical calls; must be accounted")
h("T7a", "T", "Context-feasibility guard", "If catalog + history exceed the window, prune to fit instead of failing", O, 2, "context-overflow failures at >~110 Composio tools", 4, 5, 4, 1, "ADVANCE", ["OX02"])
h("T8a", "T", "Sticky subset across turns", "Keep the selected subset stable across turns to preserve the prefix", O, 2, "prefix-cache loss from pruning", 3, 4, 4, 1, "MEASURE_ONLY", ["OX05"])
h("T9a", "T", "Parallel tool-call enablement", "parallel_tool_calls hints", "LLMCompiler", 3, "latency", 2, 2, 2, 3, "ADVANCE_LOW")
h("T10a", "T", "Argument grounding check", "Flag arguments not grounded in context (e.g. invented keys)", "BFCL", 2, "hallucinated arguments (t01 first-args wrong)", 2, 2, 3, 2, "ADVANCE_LOW")

# ------------------------------------------------------------------ context (C)
h("C1a", "C", "Observation masking keep-last-2", "Replace old tool outputs by a placeholder", "Complexity Trap 2025", 2, "context growth", 2, 5, 4, 2, "ADVANCE_LOW",
  ["OX06: only 1.4% on 13.6 tasks (short outputs)", "OX12: masking destroys prefix reuse"], contract="rewrites history: authorized only")
h("C1b", "C", "Cache-aligned masking (mask in batches at block boundaries)", "Mask only every k turns so the prefix stays reusable between masking events", O, 2, "masking vs cache conflict", 3, 4, 4, 1, "MEASURE_ONLY", ["OX12"])
h("C2a", "C", "Repeated observation dedup", "Replace a re-read identical observation with a back-reference", O, 2, "repeated reads (d05 re-reads)", 2, 4, 4, 1, "MEASURE_ONLY", ["OX12"])
h("C3a", "C", "Structured tool-result filtering", "Return only fields the agent asked for", "spec C3", 3, "large outputs", 2, 1, 2, 2, "ADVANCE_LOW")
h("C4a", "C", "Actionable error representation", "Errors carry the next valid action (e.g. list of files)", "SWE-agent ACI", 3, "stops after tool error (15 fresh)", 3, 3, 2, 2, "ADVANCE", ["OX10: 6 read_file not-found and 9 tracebacks were the final observation"])
h("C5a", "C", "Instruction re-anchoring", "Repeat task instruction after long observations", "Lost in the Middle", 2, "long-context drift", 2, 2, 4, 2, "ADVANCE_LOW")
h("C6a", "C", "Long-horizon growth cap", "Budgeted context with oldest-first masking", "MemGPT", 2, "long episodes", 1, 2, 4, 3, "ADVANCE_LOW")
h("C7a", "C", "Lossless JSON compaction of tool outputs", "Minify JSON observations (no semantic change)", O, 2, "token cost of JSON observations", 2, 4, 4, 1, "MEASURE_ONLY", ["OX12"])
h("C8a", "C", "Client-declared context contract", "Client marks which messages may be masked", "spec C8", 3, "safe masking", 2, 1, 3, 1, "ADVANCE_LOW")
h("C9a", "C", "LLMLingua-style compression", "Small-LM token dropping", "LLMLingua 2023", 2, "context cost", 2, 2, 1, 4, "ELIMINATED_SCOPE", extra_inference=True,
  contract="lossy rewrite; mandatory extra LLM is forbidden", classification="UNTESTED_LIVE")
h("C10a", "C", "Context interaction (masking x pruning x cache)", "Measure combined effect", "spec C10", 2, "interaction", 2, 3, 3, 1, "MEASURE_ONLY", ["OX12"])

# ------------------------------------------------------------------ execution (E)
h("E1a", "E", "Completion contract: one corrective continuation when the declared artifact is missing", "Client declares required artifact(s); on a final answer without them the gateway issues one bounded continuation",
  O, 3, "missing artifact at stop (20 fresh, 16 within budget)", 4, 4, 3, 2, "ADVANCE", ["OX08: break-even rescue fraction ~13%"], extra_inference=True, contract="needs a declared contract")
h("E1b", "E", "Premature-termination detector without contract", "Heuristic: last message is prose and no write happened", O, 2, "same", 3, 2, 4, 2, "ADVANCE_LOW", extra_inference=True, risk="false positives on prose tasks")
h("E2a", "E", "Deterministic verifier feedback", "Feed external verifier result once", "Self-Debug 2023", 3, "wrong_code/wrong_value", 4, 3, 2, 3, "ADVANCE", extra_inference=True)
h("E3a", "E", "Repeated invalid action detection", "Same failing call twice → inject hint", "MAST", 2, "loops", 2, 2, 4, 2, "ADVANCE_LOW")
h("E4a", "E", "Turn-budget progress signal", "Tell the model remaining turns", O, 2, "budget exhaustion with artifact missing (d05: 0 turns left)", 2, 3, 4, 2, "ADVANCE_LOW")
h("E5a", "E", "Intrinsic self-check prompt", "Ask the model to double-check without external signal", "Huang et al. 2023", 2, "reasoning errors", 1, 4, 4, 2, "ELIMINATED_EVIDENCE", ["literature: no gain or degradation"], extra_inference=True)
h("E5b", "E", "Reflexion-lite bounded retry on verified failure", "One retry with failure summary", "Reflexion", 3, "all failures", 3, 3, 2, 4, "ADVANCE_LOW", extra_inference=True)
h("E6a", "E", "Corrective inference suppression", "Skip regeneration when the parse failure is not repairable", "Phase 13.7 waste ledger", 1, "wasted regenerations", 2, 3, 5, 1, "MEASURE_ONLY")
h("E7a", "E", "Termination policy: stop hopeless episodes", "Abstain after N consecutive identical errors", O, 2, "token waste on failed episodes", 3, 3, 4, 2, "ADVANCE_LOW")
h("E8a", "E", "Tool-executor feedback: missing module hint", "On ModuleNotFoundError for pandas, say 'stdlib only'", O, 3, "pandas import failures (d05, hosted d01)", 2, 3, 2, 1, "ADVANCE_LOW")
h("E8b", "E", "Tool-confusion guard", "Detect agent tools called inside run_python (write_file(...) in code)", O, 3, "d05-style confusion", 1, 3, 2, 1, "ADVANCE_LOW")
h("E9a", "E", "Compute-offload nudge", "Instruct to compute numeric/data answers with run_python", "Toolformer", 2, "wrong_value", 1, 2, 4, 2, "ELIMINATED_EVIDENCE",
  ["OX09: wrong values mostly arose after run_python; only r03 (retrieval) skipped code"])
h("E10a", "E", "Recovery economics gate", "Allow a corrective call only when predicted rescue probability exceeds break-even", O, 2, "recovery cost", 3, 3, 4, 2, "MEASURE_ONLY", ["OX08 break-even"])

# ------------------------------------------------------------------ computation (P)
h("P1a", "P", "Physical attempt elimination (stale replay off)", "No duplicate inference on ambiguous EOF", "Phase 13.7 + lab fix 9846f62", 1, "duplicate inference", 4, 5, 5, 1, "MEASURE_ONLY",
  ["reproducer: default 1 execution; opt-in replay 2"], classification="UNTESTED_LIVE")
h("P2a", "P", "Cache-preserving representation", "Never rewrite earlier bytes; append-only transforms", O, 1, "prefix-cache loss from gateway transforms", 3, 5, 5, 1, "MEASURE_ONLY", ["OX05", "OX12"])
h("P3a", "P", "Native cache controls passthrough", "Forward cache_control/prompt-cache keys to providers that support them", "provider docs", 1, "hosted cost", 2, 2, 5, 1, "ADVANCE_LOW")
h("P4a", "P", "Cached vs uncached accounting", "Report cached_tokens separately in tokens/success", "spec P4", 1, "accounting accuracy", 2, 4, 5, 1, "MEASURE_ONLY")
h("P5a", "P", "Adaptive max_tokens", "Size output budget to the expected call type", O, 2, "KV reservation, truncation", 2, 2, 4, 2, "ADVANCE_LOW")
h("P6a", "P", "Reasoning expenditure caps", "Cap thinking tokens on hosted reasoning models", "Snell 2024", 2, "hosted cost", 2, 2, 3, 3, "ADVANCE_LOW", contract="never silent")
h("P7a", "P", "Repeated computation detection", "Detect identical requests within an episode", O, 1, "duplicate calls", 1, 3, 5, 1, "MEASURE_ONLY")
h("P8a", "P", "Backend-aware cancellation", "Abort upstream generation when client disconnects", "Phase 13.7", 1, "wasted decode", 2, 4, 5, 1, "MEASURE_ONLY", classification="UNTESTED_LIVE")
h("P9a", "P", "Workload-aware admission", "Queue by expected prompt size", "Phase 13.7 admission", 1, "tail latency", 2, 3, 5, 2, "ADVANCE_LOW")
h("P10a", "P", "KV-event-aware routing", "Route to replica holding the prefix", "Mooncake; vLLM KV events", 1, "multi-replica cache hits", 2, 2, 1, 4, "ELIMINATED_SCOPE", contract="single-GPU scope")

# ------------------------------------------------------------------ original cross-cutting hypotheses
h("O01", "G", "Nested-serialization burden is the common root of escape and literal failures", "Content that must be serialized inside a JSON string argument (code, JSON) is where Qwen2.5-7B fails: doubled escapes (code) or single-quote substitution (JSON)",
  O, 3, "422 double-escape + 59 Python-literal = 481 of 956 historical failures", 5, 3, 3, 3, "ADVANCE", ["taxonomy", "OX07"], risk="descriptive; causal test = O02/G6b live")
h("O02", "G", "Raw-content channel", "Let the model emit file content as a raw block after the tool call (heredoc-style) so no JSON escaping is needed", O, 3,
  "double-escape + literal artifacts", 5, 3, 2, 3, "ADVANCE", contract="custom protocol: agent-assisted")
h("O03", "T", "Catalog token cost is dominated by non-semantic schema annotations", "title/examples fields inflate Composio schemas", O, 2, "catalog cost", 4, 5, 4, 1, "MEASURE_ONLY", ["OX11"])
h("O04", "P", "Observation masking and prefix caching conflict", "Masking rewrites earlier messages each turn, invalidating the reusable prefix; net saving can be negative", O, 2,
  "context management cost", 4, 5, 4, 1, "MEASURE_ONLY", ["OX12"])
h("O05", "E", "Missing-artifact stops cluster in tool-calling and data tasks", "Stops occur after a lookup or read, before the write", O, 3, "E1 target selection", 3, 3, 3, 1, "MEASURE_ONLY", ["OX08 rows: t03, d02, d03, d04"])
h("O06", "T", "Context feasibility frontier", "Each model/context window has a maximum catalog size; beyond it subsetting is mandatory, not an optimization", O, 2, "overflow", 4, 5, 4, 1, "MEASURE_ONLY", ["OX02"])
h("O07", "G", "Gateway parity is the norm for model-intrinsic failures", "Direct, LiteLLM and transparent Baton produce identical failures on 23/23 non-EOF tasks; only representation changes move outcomes", O, 1,
  "attribution", 3, 4, 5, 1, "MEASURE_ONLY", ["13.7 transparent identity"], classification="UNTESTED_LIVE")
h("O08", "E", "Tool-error stops are informationless dead ends", "When the last observation is 'file not found' the model stops instead of listing files", O, 3, "15 fresh failures", 3, 3, 2, 2, "ADVANCE", ["OX10"])
h("O09", "P", "Exact token accounting enables cost-only claims without live inference", "Template+tokenizer replicate vLLM usage exactly", O, 1, "measurement", 3, 5, 5, 1, "MEASURE_ONLY",
  ["OX01: 347/347 exact"])
h("O10", "E", "Recovery is economic only above a break-even rescue rate", "Continuations pay off when rescue fraction exceeds ~13% on our tasks", O, 2, "recovery policy", 3, 4, 4, 1, "MEASURE_ONLY", ["OX08"])
h("O11", "G", "Single-quote substitution is an escaping-avoidance strategy", "The model writes {'k': 'v'} inside a JSON string to avoid \\\" escapes (no run_python repr involved in l01-l03)", O, 3,
  "Python-literal artifacts", 4, 3, 3, 2, "ADVANCE", ["trace inspection: l01-l03 wrote literals without any run_python"])
h("O12", "T", "Pruning must be prefix-stable to save compute", "A per-turn re-ranked subset loses the prefix cache each turn", O, 2, "T4 cost", 3, 4, 4, 1, "MEASURE_ONLY", ["OX05"])
h("O13", "E", "Expression-not-printed failure", "run_python with a bare final expression prints nothing; the model then stops (d04 direct)", O, 3, "silent observations", 2, 3, 2, 1, "ADVANCE_LOW",
  ["trace: d04 direct"], risk="tool-executor change (REPL-style echo) is client-side")
h("O14", "E", "Silent-output hint", "When run_python prints nothing, return 'no output; use print()'", O, 3, "O13", 2, 3, 2, 1, "ADVANCE_LOW")
h("O15", "G", "Representation-only interventions are free on tokens when they reorder", "Reordering schema properties costs 0 tokens; additions cost exactly what OX04 shows", O, 2,
  "cost model", 2, 5, 4, 1, "MEASURE_ONLY", ["OX04"])
h("O16", "C", "Truncated-observation logging hides the cost of long outputs", "Logs store 1000 chars while the model saw 6000; analyses on logs underestimate context cost", O, 1,
  "measurement validity", 2, 5, 5, 1, "MEASURE_ONLY", ["OX01 residual analysis"])
h("O17", "T", "Schema-example tokens are paid on every turn", "Composio 'examples' fields repeat per turn per tool", O, 2, "catalog cost", 3, 5, 4, 1, "MEASURE_ONLY", ["OX11"])


def main(out_dir):
    out = Path(out_dir)
    ids = [x["id"] for x in H]
    assert len(ids) == len(set(ids)), "duplicate id"
    orig = [x for x in H if x["origin"].startswith("ORIGINAL")]
    doc = {"schema": "baton.intelligence_lab.hypotheses/1", "count": len(H), "original_count": len(orig),
           "scoring": __doc__.split("Scoring")[1].split("offline_verdict")[0].strip(), "hypotheses": H}
    (out / "hypothesis_registry.json").write_text(json.dumps(doc, indent=1, ensure_ascii=False) + "\n")
    ranked = sorted([x for x in H if x["offline_verdict"] in ("ADVANCE", "ADVANCE_LOW")], key=lambda x: -x["priority"])
    screen = [x["id"] for x in ranked if x["offline_verdict"] == "ADVANCE"]
    rk = {"schema": "baton.intelligence_lab.rankings/1",
          "note": "Offline prioritization only. No intervention has been run live in this lab; no ranking implies benefit.",
          "stage_b_screening_set": screen,
          "stage_b_if_budget": [x["id"] for x in ranked if x["offline_verdict"] == "ADVANCE_LOW"],
          "measure_only": [x["id"] for x in H if x["offline_verdict"] == "MEASURE_ONLY"],
          "eliminated": {x["id"]: x["offline_verdict"] for x in H if x["offline_verdict"].startswith("ELIMINATED")},
          "ranked": [{"id": x["id"], "priority": x["priority"], "level": x["level"], "title": x["title"]} for x in ranked]}
    (out / "intervention_rankings.json").write_text(json.dumps(rk, indent=1, ensure_ascii=False) + "\n")
    from collections import Counter
    print(len(H), "hypotheses;", len(orig), "original;", Counter(x["offline_verdict"] for x in H), "screen:", screen)


if __name__ == "__main__":
    main(sys.argv[1])
