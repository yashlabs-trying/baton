# Final intelligence Pareto frontier

On the homogeneous 24-task confirmation cohort:
- Direct: 15/24, 31,895 tokens/success, 3.6 calls/success.
- Frozen k8: 24/24, 10,501, 3.0.
- k2: 24/24, 3,850, 3.0.
- Oracle: 24/24, 1,696, 3.0.

On the diverse 60-task cohort:
- Direct 1/60; k8 2/60; k2 4/60; oracle 11/60.

The frontier is conditional: k2 is efficient only on homogeneous lookup and is not recall-safe for diverse workflows. No universal policy dominates. Guided JSON is a separate structural-quality frontier, not combined with catalog pruning.
