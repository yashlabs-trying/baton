# Real agent execution results

## Status: no Q3 GPU execution

No GPU was rented or activated. `q3_gpu_manifest.json` is prepared but unrun.
The only real agent evidence is frozen Q2 (development-visible), below.

| Arm | Success | Rate |
|---|---:|---:|
| Direct native | 52/160 | 32.5% |
| LiteLLM native | 82/160 | 51.3% |
| Baton native | 52/160 | 32.5% |
| Direct raw object | 52/160 | 32.5% |
| Baton raw no-repair | 78/160 | 48.8% |
| Baton raw repair | 78/160 | 48.8% |

## Verified statements from Q2

- Baton native is task-for-task identical to direct native (52 both, 0/0).
- Baton raw beats native by +16.25 pp (26 wins, 0 losses; exact McNemar
  p?3e-8) on the frozen object-history design.
- Repair is inert: 78 both, 0 fixes, 0 regressions.
- Raw has 4 gateway errors; direct arms have 0.

## Not established

- Fresh Q3 success, speed, tokens or calls.
- A causal gateway advantage. The direct-raw control used object history; the
  encoded-history ablation changes the result.
- Context behavior at real token pressure.
- Live provider correctness.

## Prepared Q3 partition

160 tasks, seed 20261202, SHA `282234B9...`; coding 80, structured 30, agent 30,
context 20. Arm order and tier must be chosen from runtime calibration on
development-visible tasks, not success.
