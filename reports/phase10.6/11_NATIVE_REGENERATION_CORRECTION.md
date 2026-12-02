# Native regeneration correction

Root cause: `regenRequest` copied `RawBody` while changing `ToolChoice`/`ParallelToolCalls`; the backend fast path then forwarded the stale bytes.

Correction: on native regeneration, `RawBody` is cleared so the backend rebuilds from the modified IR. `TestPhase106RegenerationSendsEscalatedBody` verifies attempt 0 is the original body and attempt 1 differs and contains `"tool_choice":"required"`. Unrelated fields reachable through the IR are rebuilt by the normal serializer; unknown raw-only fields are intentionally not preserved by a semantic correction.

Attempt budgets and the existing prohibition on combining MASI with regeneration remain. Live usefulness (does the corrected attempt improve verified task success enough to justify the extra call?) is NOT TESTED and may still recommend disabling regeneration.
