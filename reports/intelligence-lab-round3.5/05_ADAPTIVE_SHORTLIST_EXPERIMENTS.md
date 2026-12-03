# Adaptive shortlist experiments

The adaptive rule chose k8 for requests containing explicit multi-step markers and k4 otherwise, with full restore.

- Confirmation 24 tasks: **24/24, 252,020 tokens** ? identical to frozen k8; the "then write" instruction triggered k8.
- Generalization 60 tasks: **2/60, 450,257 tokens** ? no improvement over frozen k8 (2/60, 451,680).
- The rule did not produce the k4 efficiency seen in the fixed-k experiment; its heuristic was not discriminative enough.
- No adaptive policy is promoted. Frozen k8 remains the reference.
