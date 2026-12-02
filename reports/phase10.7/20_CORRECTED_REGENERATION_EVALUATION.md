# Corrected regeneration evaluation

**LOCAL PASS; LIVE VALUE NOT TESTED.** The corrected gateway patches `tool_choice`/parallel fields into the raw body, preserves unrelated bytes, and a test confirms the second request contains `"tool_choice":"required"`. Whether regeneration improves natural-task success or wastes more inference remains unmeasured and must stay separate from MASI.
