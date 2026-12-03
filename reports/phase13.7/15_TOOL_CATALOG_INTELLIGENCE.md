# 15 Tool catalog intelligence

**Required-tool recall.** Imagine pruning each task's catalog to the tools that successful arms used. The tools each trajectory actually used stay inside that set in **11/11** tasks with a successful arm. This was measured, not simulated.

**Unused tools.** In the tool-calling tasks, 6 tools are offered and 2 used. `calculate_total` was never called in any of the 108 trajectories, and `list_files` appeared in only 4. Unused-tool schemas are about 18% of prompt tokens.

**Ordering, description structure and serialization.** There was no evidence of an effect in 13.6: Baton-off and Direct sent identical bytes and got identical trajectories. MASI changes serialization; report 07 covers its effect.

**Decision.** Catalog pruning is deferred to the client contract (report 14). Baton cannot know that an unused tool is unnecessary, and pruning would also break prefix reuse whenever the set changes.
