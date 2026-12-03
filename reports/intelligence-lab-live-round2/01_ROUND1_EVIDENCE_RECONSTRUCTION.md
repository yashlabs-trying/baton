# Round 1 evidence reconstruction

- Verified artifact identities: reports `25f3c900...55ed6`, evidence `eccdd0da...44f87`, bundle `20882730...151e`.
- Round 1 code state: branch `research/intelligence-discovery-v1`, HEAD `c6e96a8`; Round 2 is a separate worktree/branch.
- The Round 1 JSON reminder was appended only to the `write_file` tool description:
  ` For .json paths, content must be valid JSON (double quotes).`
- Five Round 1 wins were S_dp00/S_dp01 (invalid Python/JSON output recovered) and S_ja00/S_ja01/S_ja02 (missing config artifact recovered). The one regression was S_er01: baseline wrote count.json; reminder stopped after reading. Round 1 also had a 401 gateway configuration failure, excluded from model comparisons.
- Round 1 lexical pruning recovered all four lc tasks; oracle used the privileged `oracle_tools` list and cannot be deployed.
- Round 1 guided JSON screen had 8/8 valid and 6/8 semantic in both conditions; it was structurally saturated.
- The Round 2 reconstruction uses these exact conditions and preserves the sealed holdout.
