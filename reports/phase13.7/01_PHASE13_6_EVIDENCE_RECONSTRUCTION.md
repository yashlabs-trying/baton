# 01 Phase 13.6 evidence reconstruction

**Supplied:** `baton-qual8-real-agent-validation-2026-12-03.zip`, SHA-256 `fc81ca5d…4927`, 2,244 files. It uses Windows path separators, so it was extracted with a path-traversal check.

**Not supplied (cannot verify):**
- `baton-phase13.6-measured-candidate.bundle` (reported `4814092e…fea73e`).
- `baton-phase13.6-real-validation-reports.zip` (reported `ec607177…0b9d`).
- The `.git` directory. Branch, tag and commit `879fd9d` cannot be checked.

**Identity:**
- Production source equals Phase 13.5 `87a660d` (tree `b467c875…`) plus the `propertyNames` fix and its test, byte for byte (`diff -r`).
- This is reproduced as import commit `d2d42d4`, which is the Phase 13.7 baseline. No unrelated histories were merged.
- The measured binary `bin/baton_p13.6_linux_amd64` (SHA-256 `8cd68fd7…78b9`) was built with **go1.27.0** from `877907f+dirty`.
- The local toolchain is go1.24.7. Go's retry-decision and error-mapping functions are identical in both versions; the go1.27.0 source was fetched and diffed.

**Read:**
- All 16 Phase 13.6 reports and `REPRODUCE.md`.
- 55 evidence files, including all 108 fresh and 64 historical trajectories.
- The runner, sandbox, start scripts, arm configs and the frozen 100-task manifest.
- Phase 9, 10, 10.7, 12, 13 and 13.5 trajectory archives (811 trajectories in total).

**Missing evidence, and which conclusions it blocks:**

| Missing | Cannot be established from 13.6 data |
|---|---|
| Request/response captures | Exact rendered prompt and the model's text when it ended a turn. First divergence is localised to the turn, not the token. |
| Gateway logs (`log_level: error`, no trace) | Per-attempt connection reuse, idle age and write timing of the 7 EOFs. |
| SSH tunnel log (`/tmp/tunnel136.log`) and vLLM server log | Whether each EOF was a keep-alive close or a channel-open failure. |
| Per-call timestamps | Exact idle gaps before each failure. Task wall time and per-turn latency bound them. |

**Corrections to Phase 13.6 interpretations (from the raw data):**
1. "Direct/LiteLLM did not show it" is wrong for Direct. `hist_direct` has 2 `APIConnectionError: Connection error.` (tasks q2_create_021 and q2_create_025). That is the OpenAI SDK's form of the same upstream close.
2. Transparent Baton did not underperform Direct on model behaviour. Off the 4 EOF tasks it is identical to Direct (report 02).
3. The fresh MASI "regression" is not statistically distinguishable from zero (4 vs 1 discordant pairs, exact p = 0.375).
4. The schema corpus the oracle needed was in the repository all along: `reports/phase12-ultimate5h/evidence/composio_schemas.jsonl` (report 18).
5. The fresh harness had a defect that hit every arm. `run_python` executed `python -I -c`, so the agent's own tests could never import the workspace module, while the verifier added the path itself.
