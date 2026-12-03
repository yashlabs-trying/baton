# 00 — Research mission and baseline

**Status:** Stage A (offline) complete. Stages B–E (live) are **not run**: no GPU rental or hosted spend was authorized.

## Mission

Find mechanisms that make real models complete more verified agent work per unit of inference. The order is fixed: discover first, prove second, engineer third. This lab records what is known, what was measured offline, and what is still unproven.

## Foundation preserved

| Item | Value |
|---|---|
| Research worktree | `/home/claude/lab`, branch `research/intelligence-discovery-v1` (separate from the 13.7 branch) |
| 13.7 head the lab started from | `eebf0858cdfe23cb3223ece4a24b83db930d9717` (tree `a1bd74c4…`) |
| 13.7 artifacts | bundle `c046977e…`, patches zip `14551ac4…`, reports zip `7ea97cdb…`, live-validation zip `f1985a5e…`; all verified before work began |
| Reliability fix | `9846f62` makes stale-connection replay opt-in (see report 01 §1) |
| Foundation tests after the fix | `internal/backend`, `internal/gateway`, `internal/controlplane` pass; the race detector passes. They were re-run before the lab commit. |
| Lab code location | `tools/intelligence_lab/`, outside the production path. No gateway code depends on it. |

## Baseline: what earlier phases established

| Fact | Source |
|---|---|
| A transparent Baton matches Direct on 23 of 23 fresh tasks without EOF errors | 13.7 report 01 |
| Fresh-task success on Qwen2.5-7B-AWQ: Direct 10/27, LiteLLM 10/27, Baton-off 8/27 (EOF-affected), MASI always-on 7/27 | 13.6 evidence |
| MASI always-on does not generalize to fresh tasks (McNemar p = 0.375) | 13.7 final verdict |
| Upstream keep-alive close raced reused connections; fixed in 13.7 | 13.7 report 03 |
| No live measurement was made in 13.7 | 13.7 final verdict |

## Baseline for this lab

- The historical corpus has 1,567 deduplicated trajectories, of which 611 succeeded and 956 failed (report 01).
- The exact token model reproduces vLLM's prompt usage for 347 of 347 captured calls (report 11).
- Live evidence in this lab: **0 calls, 0 tokens, INR 0**.

## Levels of intelligence used throughout

- **Level 1, transparent:** the client's contract is unchanged and Baton acts invisibly.
- **Level 2, authorized:** Baton changes model-facing representation or history, with explicit permission.
- **Level 3, agent-assisted:** the client takes part, for example by declaring a contract or implementing a tool.
