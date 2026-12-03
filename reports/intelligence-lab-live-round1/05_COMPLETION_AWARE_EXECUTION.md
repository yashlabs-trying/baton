# Completion-aware execution

- Completion contract activated **9** times, as recorded in the trajectories.
- Verified success was **8/28 with and without** the contract.
- It added **31,006 tokens** and **11 physical calls** with no additional success.
- The intervention therefore had negative economics in this round: additional inference did not rescue a task.
- The contract did not trigger on tasks that exhausted turns before a final answer; the detector only sees final answers. Several failures were max-turn/tool-loop failures, not premature prose stops.
- No hidden verifier feedback was given to the model; the continuation only stated that a declared required artifact was missing.

**Classification: NO MEASURABLE BENEFIT / negative economics in this screen. It must not be promoted; retest on tasks with triggered premature stops and compare against a budget-matched generic continuation.**
