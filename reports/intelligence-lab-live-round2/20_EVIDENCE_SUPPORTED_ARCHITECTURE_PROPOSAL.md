# Evidence-supported architecture proposal

Only one component has strong Round 2 evidence: **bounded, authorized tool-catalog selection with restoration**.

Minimal proposed research architecture:
1. Compile a per-request tool capability index from names, descriptions and parameter names.
2. Select a sticky BM25 shortlist within an authorized tool-count/token budget.
3. Always retain the four basic workspace tools and require explicit client authorization.
4. If the model requests a pruned tool, restore the full catalog for the next turn.
5. Validate every call against the original schema; never change the original contract.
6. Record catalogue size, selected tools, restore events, tokens and outcome.

Do not add: JSON reminder, completion continuation, typed JSON tool, dependency graph, cross-model policy, or cache-management claims until independently supported. No production Go implementation in this round.
