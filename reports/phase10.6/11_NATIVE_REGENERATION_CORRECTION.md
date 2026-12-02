# Native regeneration correction

Root cause: `regenRequest` copied `RawBody` while changing `ToolChoice`/`ParallelToolCalls`; the backend fast path then forwarded the stale bytes.

Correction: on native regeneration, the correction fields are patched in place in `RawBody` while every unrelated byte is preserved; if patching fails, the request falls back to rebuilding from the modified IR. `TestPhase106RegenerationSendsEscalatedBody` verifies attempt 0 is the original body and attempt 1 differs and contains `"tool_choice":"required"`. The raw-body patcher preserves every unrelated byte, including unknown allowlisted fields.

Attempt budgets and the existing prohibition on combining MASI with regeneration remain. Live usefulness (does the corrected attempt improve verified task success enough to justify the extra call?) is NOT TESTED and may still recommend disabling regeneration.
