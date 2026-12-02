# Repository and baseline integrity

Base candidate: `da4e28a` (Phase 10.5 import, byte-identical to the supplied ZIP across 1,404 files). New Phase 10.6 branch: `feature/phase10.6-correctness-and-waste-elimination`.

Production commits:

- `a8fb076` — schema reference/dialect correction.
- `a5f2e85` — MASI selected-backend binding.
- `58bdca9` — regeneration rebuild and retry guidance.
- `a81b6f5` — corrected capture proxy and audit probes.
- 31b8a5e - preserve unrelated raw bytes during regeneration.

No historical candidate or Phase 10.5 evidence was overwritten. Production diff from `da4e28a`: 3 files, +140/−9 lines. Test additions: 5 files, 192 lines. No dependency or module change.

The Phase 10.5 worktree remains the source of the audit fixtures and evidence; this worktree is an isolated development branch.
