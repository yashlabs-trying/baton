# 02 — Research literature review

**Status:** complete. Manifest: `evidence/research_source_manifest.json` lists **51 sources**: 33 papers or official documents and 17 source implementations at exact commits, plus one documentation entry.

## How the sources were checked

| Verification | Count | Method |
|---|---:|---|
| `web_verified` | 14 | Title and arXiv id confirmed by web search in this session |
| `git_resolved` | 17 | Repository HEAD commit resolved with `git ls-remote` on 2026-12-03 |
| `phase13_7_carried` | 2 | Verified in Phase 13.7 |
| `recalled` | 18 | arXiv id from prior knowledge. arXiv's API refused automated fetches (robots_disallowed), so these were not re-fetched. |

Every manifest entry records:
- the mechanism;
- the reported result;
- applicability to Baton;
- whether it needs additional inference;
- whether it preserves the execution contract;
- the hypotheses it informs.

## Findings that shaped the hypotheses

**Representation and structured generation**
- Tam et al. (2408.02442) find that format restrictions degrade reasoning. Tool-call JSON is a format restriction, so the hypotheses keep reasoning out of constrained fields.
- Sclar et al. (2310.11324) find up to 76 accuracy points of spread from formatting alone. Representation is therefore both a lever and a confound, and every representation change gets a paired control.
- JSONSchemaBench (2501.10868) and DOMINO (2403.06988) show that grammar engines differ in schema coverage, and that naive constraints can split tokens and hurt accuracy. Gateway-forced grammars must not fight the tokenizer.
- XGrammar, llguidance and Outlines show that constraints are cheap at the runtime. The real limit is *what* is constrained: a free-text string field is never constrained, which is the §14 finding.

**Tool intelligence**
- Less-is-More (2411.15399) reports that fewer tools raise function-calling success and cut execution time by up to 70%.
- Anthropic's tool search reports about 85% fewer tool-definition tokens, a large accuracy gain (49% → 74%), and degradation beyond 30–50 tools.
- The lab measured the catalog cost exactly (OX02/OX03/OX11).

**Context**
- Lindenbauer et al. (2508.21433) find that observation masking matches summarization at half the cost on SWE-bench.
- This lab found that on short-observation tasks the saving is small (1.4%). Masking also breaks prefix reuse (O04, report 09).
- Lost in the Middle (2307.03172) motivates instruction re-anchoring (C5a, low priority).

**Execution**
- Self-Debug (2304.05128) finds gains when external execution feedback exists.
- Huang et al. (2310.01798) find no gain, or degradation, from intrinsic self-correction. E5a was therefore eliminated, and E1a/E2a rely only on external signals: artifact existence and verifier output.
- MAST (2503.13657) names premature termination and missing verification as dominant failure modes. Our `stopped_before_artifact` class is the same phenomenon.

**Computation**
- PagedAttention and SGLang reuse KV cache only for an exact prefix, in blocks. Any gateway transform that rewrites earlier bytes destroys that reuse (P2a, O04, O12).

## What the literature does not settle for us

None of these results was measured on Qwen2.5-7B-AWQ with our tools and verifiers. Every literature-derived hypothesis is therefore UNTESTED_LIVE until Stage B.
