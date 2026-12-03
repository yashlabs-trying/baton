# Complete regression forensics

- **Frozen k8 generalization:** 2 wins, 1 loss vs Direct; 57 both-failure. The single loss and low overall success are model/orchestration failures; the required tools were present (k8 recall 100%).
- **Oracle generalization:** 11 wins, 1 loss; 48 both-failure. Even privileged selection leaves a large model/tool-execution floor.
- **k2 generalization:** 4/60 vs 1/60; required recall only 78.3%, so some failures are selection-exclusion risks; others remain model failures.
- **Shortlist confirmation:** no losses; all K variants 24/24 on homogeneous lookup, so k2's efficiency is real but not general.
- **Guided JSON:** 23 valid, 20 semantic; four failures are semantic/shape issues, not just syntax.
- No cache or latency regression claim can be made because those metrics are unknown.
