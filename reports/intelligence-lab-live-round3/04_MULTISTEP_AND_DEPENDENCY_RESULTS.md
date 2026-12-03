# Multi-step and dependency results

- Multi-step family: **0/20** for Direct, frozen k8 and k2; oracle **0/20** as well. The model did not complete search→retrieve→write reliably.
- Long-horizon family: Direct 0/10, k8 1/10, k2 3/10, oracle 7/10.
- Cross-application: Direct 1/10, k8 1/10, k2 1/10, oracle 1/10.
- Dependency expansion was **NOT TESTED**; no trusted dependency metadata was frozen.
- Required-tool recall was measured offline: k8 100%, k6 98.3%, k4 96.7%, k2 78.3%. k2's multi-step recall was 60%.
- A selector cannot be credited for success when the model fails after the required tools are visible. This cohort is floor-limited.
