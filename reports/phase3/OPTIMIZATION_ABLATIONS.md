# Phase 3 — Optimization Ablations

Date: 2026-11-29. Controlled 7B/seed 123/T=0 unless noted.

| Condition | Description | Success | GPU-s/success |
|---|---|---:|---:|
| A | Direct native | 40/50 | 2.16 |
| B | Direct raw, upstream parser | 40/50 | 2.14 |
| C | Direct raw + equivalent R4 | 48/50 | 2.25 |
| D | Baton native | 40/50 | 2.18 |
| E | Baton raw + R4 | 47/50 | 2.26 |
| F | Failure prevention only | **not implemented / BLOCKED** | — |
| G | Recovery-cost optimization only | **not implemented / BLOCKED** | — |
| H | Complete approved optimization | = E, no extra optimization | 47/50 | 2.26 |

## Findings

- Parser and validation alone: 40/50 (D/B/E without recovery).
- Recovery alone: +7 (Baton) / +8 (direct raw) tasks, +5–6% GPU-s/success.
- No evidence that Baton's parser, rendering, or protocol layer improves task success.
- No cheaper prevention/repair was live-validated. A restricted literal parser was
  prototyped offline only; defect-specific recovery text was reverted because it was not
  validated.

## Acceptance decisions

- Keep the validated generic R4 instruction.
- Keep native path as default; raw must be configured explicitly for failure visibility.
- Do not add an adaptive selector: the static profile is sufficient and the causal
  experiment does not identify a runtime signal that would beat it.
- Do not implement prevention without a sealed evaluation; the 1.85 target is unmet.

## Statistical note

A vs E and A vs B+regen are paired on the same 50 tasks; discordant counts 7/0 and 8/0,
McNemar exact p=0.0156 and 0.0078. These are development tasks that influenced design;
they are not a sealed confirmation.
