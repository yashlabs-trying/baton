# 22: Profile promotion criteria

A profile can move from `experimental` to `promoted`, which is required
before any `auto` mode exists, only when every gate in
`evidence/profile_promotion_checklist.json` is MET:

| Gate | State now |
|---|---|
| Causal mechanism by direct intervention (H1) and reversal (H2) | pending GPU |
| Runtime identity fully recorded (weights revision, served template digest, vLLM version, env) | pending GPU |
| Original validation complete for affected constraints | met locally |
| Streaming integrity | met locally |
| No unauthorized relaxation | met locally |
| Benefit on fresh tasks (H4) | pending GPU |
| No escape-control regression (H5) | pending GPU |
| General non-inferiority at 3 pp | **not achievable with current partitions**: needs ~262–873 paired general tasks, depending on discordance (α 0.025 one-sided, power 0.8) |
| Adversarial tests | met locally |
| Overhead acceptable | met locally |
| Rollback | met |

If the general-workload sample can't be afforded, the profile **stays
experimental**. Explicit operator opt-in is the honest product position.
