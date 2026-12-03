# 14 — Frozen task partitions

**Status:** frozen. Files: `evidence/task_manifest.json`, `evidence/development_partition.json`, `evidence/sealed_holdout_commitment.json`. The sealed file is delivered separately and is not in git.

| Partition | Tasks | Content | State |
|---|---:|---|---|
| Historical regression | 13.6 executed tasks (`frozen_task_manifest.json`) | Already run in 13.6 | Forensics only, never used for selection |
| Screening (S) | 28 | 7 families × 4, seed 41001 | Open |
| Replication (R) | 28 | 7 families × 4, seed 52002, disjoint phrasing and items | Open; do not inspect results before Stage C |
| Sealed holdout (H) | 42 | 7 families × 6, secret seed, disjoint phrasing and items | Sealed. SHA-256 `2a3d601c3fac5f5dc67bc88918a4265bacb0f5a68eaa859c40c4deb10d1e3ca2` |

## Families

| Family | Code | Description | Targets | Provisional tier |
|---|---|---|---|---|
| JSON artifact | `ja` | Facts in `notes.txt` → `config.json` (exact match) | M14a, M14b, G6b | moderate |
| Long log | `lr` | Find the one FATAL line among 250–450 → `answer.json` | M14a, C1a | difficult |
| Data | `dp` | CSV aggregation → `report.json` | M14a, E1a | moderate |
| Tool lookup | `tc` | `lookup_record`, then write | E1a, O05 | moderate |
| Error recovery | `er` | The instruction names a file that exists under another name | C4a, O08 | difficult |
| Code fix | `cf` | Fix a function; tested in the sandbox | G7a, O01 | moderate |
| Large catalog | `lc` | `tc` plus 20/60 Composio tools (H: 20/40/60/80) | T2, T4a, T4b, G4b | difficult |

## Validation

For all 98 tasks:
- the reference solution passes;
- the untouched initial workspace fails.

Code tasks are checked in Bubblewrap.

## Difficulty calibration

Tiers are **provisional**, based on historical analogs. 13.6 Direct success by family prefix is in `task_manifest.json`.

Stage B Direct results recalibrate them, using success over 3 repeats:
- easy: ≥ 0.67;
- moderate: 0.34–0.66;
- difficult: < 0.34.

Tasks that are easy for every arm are reported but carry no information about interventions.

## Rules

- H is opened once, at Stage D, only for mechanisms frozen after Stage C.
- No tuning afterwards.
- **Limitation:** the lab author wrote the H phrasing pools, which are visible in `tasks_gen.py`. The instance values come from a secret seed stored only in the sealed file.
