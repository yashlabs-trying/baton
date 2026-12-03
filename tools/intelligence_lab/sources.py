"""Research source manifest (papers and source implementations).

verification:
  web_verified      - title/id confirmed by a web search in this research session
  git_resolved      - repository HEAD commit resolved with `git ls-remote` on 2026-12-03
  phase13_7_carried - verified in Phase 13.7 and carried over unchanged
  recalled          - identifier from the author's knowledge; not re-fetched this session
                      (arXiv's API refused automated fetches, robots_disallowed)
"""
import json
import sys
from pathlib import Path

C = "2026-12-03"
S = []


def add(id, title, url, version, verification, domain, mechanism, results, applicability,
        extra_inference, preserves_contract, informs):
    S.append(dict(id=id, title=title, url=url, version_or_commit=version, verification=verification,
                  domain=domain, mechanism=mechanism, reported_results=results,
                  applicability_to_baton=applicability, requires_additional_inference=extra_inference,
                  preserves_execution_contract=preserves_contract, informs_hypotheses=informs))


# ---- prompt / representation / structured generation -------------------------------------
add("tam2024", "Let Me Speak Freely? A Study on the Impact of Format Restrictions on Performance of Large Language Models",
    "https://arxiv.org/abs/2408.02442", "arXiv 2408.02442", "web_verified", "generation",
    "Compare free-form vs JSON/XML/YAML-restricted outputs and constrained decoding",
    "Stricter format restrictions degrade reasoning accuracy; classification can benefit",
    "Supports keeping reasoning outside the constrained argument; motivates 'plan-then-structure' arms", False, True,
    ["G03", "G04", "G05"])
add("jsonschemabench2025", "Generating Structured Outputs from Language Models: Benchmark and Studies (JSONSchemaBench)",
    "https://arxiv.org/abs/2501.10868", "arXiv 2501.10868", "web_verified", "structured generation",
    "10K real JSON Schemas; coverage/compliance/quality across Guidance, Outlines, llama.cpp, XGrammar, OpenAI, Gemini",
    "Engines differ widely in schema-feature coverage; constrained decoding can improve downstream quality",
    "Schema-feature coverage matters more than raw speed for gateway-side constraints", False, True, ["G01", "G02", "G09"])
add("domino2024", "Guiding LLMs The Right Way: Fast, Non-Invasive Constrained Generation (DOMINO)",
    "https://arxiv.org/abs/2403.06988", "arXiv 2403.06988 (ICML 2024)", "web_verified", "structured generation",
    "Subword-aligned constraint enforcement", "Token misalignment caused by naive constraints harms accuracy",
    "Warns against gateway-forced grammars that split tokens unnaturally (e.g. forcing escapes)", False, True, ["G06", "G09"])
add("sclar2024", "Quantifying Language Models' Sensitivity to Spurious Features in Prompt Design",
    "https://arxiv.org/abs/2310.11324", "arXiv 2310.11324 (ICLR 2024)", "web_verified", "representation",
    "FormatSpread: measure accuracy spread over semantically equivalent prompt formats",
    "Up to 76 accuracy points spread from formatting alone on LLaMA-2-13B",
    "Gateway-controlled representation (schema order, separators) is a plausible lever; also a confound to control", False, True,
    ["G07", "G08", "T08"])
add("outlines2023", "Efficient Guided Generation for Large Language Models",
    "https://arxiv.org/abs/2307.09702", "arXiv 2307.09702", "recalled", "structured generation",
    "FSM-indexed regex/JSON-schema guided decoding", "Constant-time per-token masking",
    "Backend for typed-artifact grammars if a runtime exposes it", False, True, ["G01", "G02"])
add("outlines_repo", "dottxt-ai/outlines", "https://github.com/dottxt-ai/outlines", "38a453c85ec108ab2e4e90c0323b94bebc386f06",
    "git_resolved", "structured generation", "Reference implementation of guided generation", "n/a (implementation)",
    "Reference for json-schema→regex coverage", False, True, ["G01"])
add("xgrammar2024", "XGrammar: Flexible and Efficient Structured Generation Engine for Large Language Models",
    "https://arxiv.org/abs/2411.15100", "arXiv 2411.15100", "recalled", "structured generation",
    "Context-independent token precomputation + persistent stack for CFGs", "Low-overhead CFG decoding; default in vLLM/SGLang",
    "The engine actually behind vLLM guided tool calls; constraints are cheap at the runtime", False, True, ["G01", "P05"])
add("xgrammar_repo", "mlc-ai/xgrammar", "https://github.com/mlc-ai/xgrammar", "e8c7448bd3bec1286fce0a7085535f0e2d6c3e97",
    "git_resolved", "structured generation", "Implementation", "n/a", "Grammar engine used by vLLM", False, True, ["G01"])
add("llguidance_repo", "guidance-ai/llguidance", "https://github.com/guidance-ai/llguidance", "4b1bdd7eaab212dacdbcebcd71ad84d194dfc629",
    "git_resolved", "structured generation", "Earley/derivative-based constraint engine with lexer", "n/a",
    "Alternative backend; supports lazy grammars and tool-call triggers", False, True, ["G01", "G10"])
add("hermes_fc_repo", "NousResearch/Hermes-Function-Calling", "https://github.com/NousResearch/Hermes-Function-Calling",
    "ea3c4723e4cefdac760d483ccac6c8a428c95ab8", "git_resolved", "tool representation",
    "<tool_call> JSON-in-tags format used by Qwen2.5", "n/a",
    "Defines the exact surface Qwen2.5 emits; double-escape lives inside this JSON string", False, True, ["G06", "G10"])
add("qwen25_repo", "QwenLM/Qwen2.5", "https://github.com/QwenLM/Qwen2.5", "7a2f61ffc7a20d47efcd2bf97f6f2bf52729042e",
    "git_resolved", "tool representation", "Qwen2.5 function-calling guidance (Hermes template)", "n/a",
    "Tokenizer/template ground truth for exact token accounting", False, True, ["P01", "T01"])
add("dspy2023", "DSPy: Compiling Declarative Language Model Calls into Self-Improving Pipelines",
    "https://arxiv.org/abs/2310.03714", "arXiv 2310.03714", "recalled", "prompt optimization",
    "Compile LM pipelines by optimizing demonstrations/instructions against a metric", "Large gains over hand prompts on GSM8K/HotPotQA",
    "Offline prompt/tool-description optimization is agent-side or authorized (Level 2); never transparent", True, False, ["G08", "T09"])
add("dspy_repo", "stanfordnlp/dspy", "https://github.com/stanfordnlp/dspy", "58a83e3a2d74e7083b42ea2fcd304b5a4014dc01",
    "git_resolved", "prompt optimization", "Implementation", "n/a", "Optimizer reference", True, False, ["G08"])
add("gepa2025", "GEPA: Reflective Prompt Evolution Can Outperform Reinforcement Learning",
    "https://arxiv.org/abs/2507.19457", "arXiv 2507.19457 (ICLR 2026)", "web_verified", "prompt optimization",
    "Reflective, Pareto-based evolution of prompts from traces", "Outperforms GRPO by ~6% avg with up to 35x fewer rollouts",
    "Candidate for offline tool-description evolution against our verifiers (Level 2, needs live rollouts)", True, False, ["T09", "G08"])
add("gepa_repo", "gepa-ai/gepa", "https://github.com/gepa-ai/gepa", "ce5b0d6e3d6af6c6dbec6de2c54536bbb961d309",
    "git_resolved", "prompt optimization", "Implementation", "n/a", "Optimizer reference", True, False, ["T09"])

# ---- tool intelligence --------------------------------------------------------------------
add("lessismore2024", "Less is More: Optimizing Function Calling for LLM Execution on Edge Devices",
    "https://arxiv.org/abs/2411.15399", "arXiv 2411.15399 (DATE 2025)", "web_verified", "tool",
    "Dynamically reduce the tool set presented to the model", "Higher function-calling success; up to 70% execution-time reduction",
    "Direct support for catalog subsetting (T02-T05); must preserve the client's tool contract", False, "conditional",
    ["T02", "T03", "T04"])
add("anthropic_tool_search", "Anthropic: Advanced tool use / Tool search tool (defer_loading)",
    "https://www.anthropic.com/engineering/advanced-tool-use", "docs as of 2025-11", "web_verified", "tool",
    "Deferred tool loading discovered via a search tool", "~85% tool-definition token reduction; Opus 4 MCP eval 49%→74%; selection degrades past 30-50 tools",
    "Deferred discovery (T06) changes the protocol: Level 3 (agent-assisted) unless the gateway emulates it", True, False, ["T06", "T07"])
add("gorilla2023", "Gorilla: Large Language Model Connected with Massive APIs", "https://arxiv.org/abs/2305.15334",
    "arXiv 2305.15334", "recalled", "tool", "Retrieval-aware fine-tuning for API calls", "Fewer hallucinated APIs with retriever",
    "Retrieval quality bounds subset methods; oracle arm measures that bound", False, True, ["T05"])
add("bfcl2025", "The Berkeley Function Calling Leaderboard (BFCL): From Tool Use to Agentic Evaluation of LLMs",
    "https://proceedings.mlr.press/v267/patil25a.html", "ICML 2025, PMLR 267:48371-48392", "web_verified", "tool",
    "AST/executable evaluation of function calls incl. multi-turn, irrelevance", "Leaderboard; multi-turn remains hard",
    "Evaluation design (irrelevance, multi-turn) informs our tool tasks", False, True, ["T01", "T10"])
add("gorilla_repo", "ShishirPatil/gorilla (BFCL)", "https://github.com/ShishirPatil/gorilla", "6ea57973c7a6097fd7c5915698c54c17c5b1b6c8",
    "git_resolved", "tool", "BFCL implementation", "n/a", "Evaluation reference", False, True, ["T10"])
add("toolllm2023", "ToolLLM: Facilitating Large Language Models to Master 16000+ Real-world APIs",
    "https://arxiv.org/abs/2307.16789", "arXiv 2307.16789", "recalled", "tool", "API retriever + DFSDT search",
    "Retriever + tree search improves pass rate on ToolBench", "Large-catalog retrieval precedent; DFS costs extra calls", True, True, ["T05"])
add("toolformer2023", "Toolformer: Language Models Can Teach Themselves to Use Tools", "https://arxiv.org/abs/2302.04761",
    "arXiv 2302.04761", "recalled", "tool", "Self-supervised tool-call insertion", "Calculator/QA tools improve zero-shot tasks",
    "Supports arithmetic offload hypothesis (E07); training not in scope", False, True, ["E07"])
add("taubench2024", "τ-bench: A Benchmark for Tool-Agent-User Interaction in Real-World Domains",
    "https://arxiv.org/abs/2406.12045", "arXiv 2406.12045", "recalled", "tool/execution",
    "Database-state verification and pass^k reliability", "Agents are inconsistent across repeated trials (pass^k drops)",
    "Adopt pass^k-style repeated trials and state-based verification", False, True, ["E01"])
add("taubench_repo", "sierra-research/tau-bench", "https://github.com/sierra-research/tau-bench", "59a200c6d575d595120f1cb70fea53cef0632f6b",
    "git_resolved", "tool/execution", "Implementation", "n/a", "Verification design reference", False, True, ["E01"])
add("llmcompiler2023", "An LLM Compiler for Parallel Function Calling", "https://arxiv.org/abs/2312.04511",
    "arXiv 2312.04511", "recalled", "execution", "Planner emits DAG of calls executed in parallel",
    "Latency and cost reductions vs ReAct on parallelizable tasks", "Agent-side (Level 3); gateway cannot reorder agent tool execution", True, False, ["E09"])
add("llmcompiler_repo", "SqueezeAILab/LLMCompiler", "https://github.com/SqueezeAILab/LLMCompiler", "a00c9d35507507da70e8c637eee64efc8c1857ae",
    "git_resolved", "execution", "Implementation", "n/a", "Reference", True, False, ["E09"])

# ---- context -------------------------------------------------------------------------------
add("lostmiddle2023", "Lost in the Middle: How Language Models Use Long Contexts", "https://arxiv.org/abs/2307.03172",
    "arXiv 2307.03172v3 (TACL 2024)", "web_verified", "context",
    "Vary position of relevant info in long contexts", "U-shaped accuracy; middle positions degrade",
    "Position of task instruction/tool docs vs observations may matter (C04)", False, True, ["C04"])
add("complexitytrap2025", "The Complexity Trap: Simple Observation Masking Is as Efficient as LLM Summarization for Agent Context Management",
    "https://arxiv.org/abs/2508.21433", "arXiv 2508.21433", "phase13_7_carried", "context",
    "Mask old observations vs LLM summarization", "Masking halves cost at equal solve rate on SWE-bench Verified",
    "Transparent candidate (C01) but rewrites history the client sent: Level 2 (authorized)", False, "conditional", ["C01", "C02"])
add("llmlingua2023", "LLMLingua: Compressing Prompts for Accelerated Inference of Large Language Models",
    "https://arxiv.org/abs/2310.05736", "arXiv 2310.05736v2 (EMNLP 2023)", "web_verified", "context",
    "Small-LM perplexity-based token dropping with budget controller", "Up to 20x compression with small loss",
    "Needs an extra model (forbidden as mandatory); lossy rewrite of user content → Level 2 at most", True, False, ["C08"])
add("llmlingua_repo", "microsoft/LLMLingua", "https://github.com/microsoft/LLMLingua", "2c6af3f84b9a8f85d6b0903ec13dbed26b7dccf8",
    "git_resolved", "context", "Implementation", "n/a", "Reference", True, False, ["C08"])
add("memgpt2023", "MemGPT: Towards LLMs as Operating Systems", "https://arxiv.org/abs/2310.08560", "arXiv 2310.08560",
    "recalled", "context", "Paged virtual context with explicit memory tools", "Extends effective context for long chats/docs",
    "Agent-side memory (Level 3); reference only", True, False, ["C09"])
add("letta_repo", "letta-ai/letta (MemGPT)", "https://github.com/letta-ai/letta", "8816d3a8516893bfdc0fa14bfb1235226012e295",
    "git_resolved", "context", "Implementation", "n/a", "Reference", True, False, ["C09"])

# ---- execution / feedback -----------------------------------------------------------------
add("react2022", "ReAct: Synergizing Reasoning and Acting in Language Models", "https://arxiv.org/abs/2210.03629",
    "arXiv 2210.03629", "recalled", "execution", "Interleave reasoning traces and actions", "Better than act-only/CoT-only on HotpotQA/ALFWorld",
    "Baseline agent loop used by our runner", False, True, ["E03"])
add("reflexion2023", "Reflexion: Language Agents with Verbal Reinforcement Learning", "https://arxiv.org/abs/2303.11366",
    "arXiv 2303.11366", "recalled", "execution", "Verbal self-reflection from external feedback across trials",
    "Large pass@1 gains on HumanEval with test feedback", "Retry-with-feedback costs whole extra episodes: economics must be measured", True, False, ["E04", "E05"])
add("selfrefine2023", "Self-Refine: Iterative Refinement with Self-Feedback", "https://arxiv.org/abs/2303.17651",
    "arXiv 2303.17651", "recalled", "execution", "Generate→self-feedback→refine loop", "Gains on several generation tasks",
    "Intrinsic feedback; weak for reasoning per Huang et al.", True, True, ["E05"])
add("selfdebug2023", "Teaching Large Language Models to Self-Debug", "https://arxiv.org/abs/2304.05128",
    "arXiv 2304.05128v2 (ICLR 2024)", "web_verified", "execution", "Debug own program from execution/unit-test feedback",
    "Up to ~12% gains where unit tests exist; matches 10x-sample baselines", "Supports verifier-feedback continuation (E02/E04) when an external signal exists", True, True,
    ["E02", "E04"])
add("cannotselfcorrect2023", "Large Language Models Cannot Self-Correct Reasoning Yet", "https://arxiv.org/abs/2310.01798",
    "arXiv 2310.01798v2 (ICLR 2024)", "web_verified", "execution", "Intrinsic self-correction without external feedback",
    "No gain and sometimes degradation without external feedback", "Rules out 'ask the model to double-check' without a verifier signal (negative prior for E05)", True, True,
    ["E05"])
add("snell2024", "Scaling LLM Test-Time Compute Optimally can be More Effective than Scaling Model Parameters",
    "https://arxiv.org/abs/2408.03314", "arXiv 2408.03314", "recalled", "computation",
    "Compute-optimal allocation of best-of-N / revisions by difficulty", "Difficulty-adaptive allocation beats uniform best-of-N",
    "Motivates difficulty-gated recovery budgets (E06/P08)", True, True, ["E06", "P08"])
add("sweagent2024", "SWE-agent: Agent-Computer Interfaces Enable Automated Software Engineering",
    "https://arxiv.org/abs/2405.15793", "arXiv 2405.15793 (NeurIPS 2024)", "web_verified", "tool/execution",
    "Agent-computer interface design incl. linter-guarded edits and concise feedback", "ACI design materially changes solve rate",
    "Direct precedent for actionable tool errors (E03) and guarded artifact writes (G02)", False, "conditional", ["E03", "G02"])
add("sweagent_repo", "SWE-agent/SWE-agent", "https://github.com/SWE-agent/SWE-agent", "3ea751c087f32b16e039a2233dd6eefecef325d5",
    "git_resolved", "tool/execution", "Implementation", "n/a", "Reference", False, True, ["E03"])
add("mast2025", "Why Do Multi-Agent LLM Systems Fail? (MAST)", "https://arxiv.org/abs/2503.13657",
    "arXiv 2503.13657 (NeurIPS 2025)", "web_verified", "failure taxonomy",
    "14 failure modes incl. premature termination and missing verification", "Specification and verification failures dominate",
    "Our taxonomy's 'stopped_before_artifact' class maps to MAST termination/verification modes", False, True, ["E01", "E02"])
add("autogen_repo", "microsoft/autogen", "https://github.com/microsoft/autogen", "8390985108cb1e3881f5f7297765758d8ad2540c",
    "git_resolved", "execution", "Multi-agent framework with termination conditions", "n/a", "Termination-condition design reference", False, True, ["E01"])

# ---- computation / serving ----------------------------------------------------------------
add("pagedattention2023", "Efficient Memory Management for Large Language Model Serving with PagedAttention",
    "https://arxiv.org/abs/2309.06180", "arXiv 2309.06180 (SOSP 2023)", "recalled", "computation",
    "Paged KV cache; block sharing", "2-4x throughput vs prior systems", "Prefix block sharing is what canonical ordering would exploit (P02)", False, True, ["P02"])
add("vllm_repo", "vllm-project/vllm", "https://github.com/vllm-project/vllm", "07224f2fcd46d5fcb8e732fd5a19561191cdc6d4",
    "git_resolved", "computation", "Serving runtime incl. automatic prefix caching, hermes tool parser", "n/a",
    "Runtime under test; prefix caching is hash-of-block-tokens (exact prefix only)", False, True, ["P02", "P03"])
add("sglang2023", "SGLang: Efficient Execution of Structured Language Model Programs", "https://arxiv.org/abs/2312.07104",
    "arXiv 2312.07104", "recalled", "computation", "RadixAttention prefix reuse + compressed FSM decoding",
    "Up to several-x throughput on structured workloads", "Radix reuse rewards stable prefixes across agent turns", False, True, ["P02"])
add("sglang_repo", "sgl-project/sglang", "https://github.com/sgl-project/sglang", "939df85062d5d235fb7cfbaa410ecea462f394a9",
    "git_resolved", "computation", "Implementation", "n/a", "Alternative runtime", False, True, ["P02"])
add("mooncake2024", "Mooncake: A KVCache-centric Disaggregated Architecture for LLM Serving",
    "https://arxiv.org/abs/2407.00079", "arXiv 2407.00079", "recalled", "computation", "KV-cache-centric scheduling, disaggregated prefill",
    "Higher effective capacity under SLOs", "Cache-aware routing only matters with multiple replicas (out of current scope)", False, True, ["P06"])
add("cacheblend2024", "CacheBlend: Fast Large Language Model Serving for RAG with Cached Knowledge Fusion",
    "https://arxiv.org/abs/2405.16444", "arXiv 2405.16444", "recalled", "computation", "Reuse non-prefix KV with selective recompute",
    "TTFT reduction for RAG", "Requires runtime changes; not gateway-controllable", False, True, ["P07"])
add("promptcache2023", "Prompt Cache: Modular Attention Reuse for Low-Latency Inference", "https://arxiv.org/abs/2311.04934",
    "arXiv 2311.04934", "recalled", "computation", "Reusable attention states for prompt modules", "TTFT reductions",
    "Runtime feature; reference only", False, True, ["P07"])
add("vllm_batch_invariance", "vLLM batch invariance / SGLang deterministic inference",
    "https://docs.vllm.ai/", "docs (VLLM_BATCH_INVARIANT=1); SGLang --enable-deterministic-inference", "phase13_7_carried",
    "methodology", "Batch-invariant kernels make temperature-0 reproducible", "Non-determinism under dynamic batching otherwise",
    "Required for paired comparisons; else use repeated trials", False, True, ["methodology"])
add("litellm_repo", "BerriAI/litellm", "https://github.com/BerriAI/litellm", "9d888a307b7feb72fb6d8a1356c54c4cec1796de",
    "git_resolved", "comparison arm", "Gateway; strips additionalProperties for some providers; retries connection errors",
    "n/a", "Arm B reference; LiteLLM's schema stripping explains its Phase 9 parity with MASI", False, True, ["G01"])


def main(out):
    by = {}
    for s in S:
        by[s["verification"]] = by.get(s["verification"], 0) + 1
    papers = sum(1 for s in S if "arxiv" in s["url"] or "mlr.press" in s["url"] or "anthropic.com" in s["url"])
    repos = sum(1 for s in S if "github.com" in s["url"])
    doc = {"schema": "baton.intelligence_lab.sources/1", "compiled": C, "count": len(S),
           "papers_or_docs": papers, "source_implementations": repos, "by_verification": by, "sources": S}
    Path(out).write_text(json.dumps(doc, indent=1, ensure_ascii=False) + "\n", encoding="utf-8")
    print(len(S), by, "papers", papers, "repos", repos)


if __name__ == "__main__":
    main(sys.argv[1])
