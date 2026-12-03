# 17 — Intelligence efficiency frontier

**Status: PENDING LIVE.** A frontier needs both axes: verified success, and cost.

- **Cost axis:** exact offline values in `evidence/pareto_frontier.json`: full, oracle and deferred catalogs at 5–250 tools (report 08).
- **Quality axis:** unmeasured. No frontier point is claimed.

Stage B–D will produce the frontier from:
- tokens per verified success, with cluster-bootstrap CIs;
- physical attempts per verified success;
- wall time per verified success,

for each condition against `A_direct`. The analysis code exists (`lab/analysis.py: tokens_per_success`).
