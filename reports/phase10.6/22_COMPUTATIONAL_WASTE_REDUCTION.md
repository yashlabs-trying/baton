# Computational waste reduction

Before: a native regeneration attempt could consume a full model call without sending the intended correction. After: the corrective body is rebuilt and contains `tool_choice:required`; the test proves the wire change. This eliminates a demonstrated ineffective attempt, but the corrected mechanism's live usefulness is unverified.

Before: a deterministic model-tool 502 produced 3 physical requests in openai-python 3.19.2. After: 1, via `X-Should-Retry:false`. That is a 66.7% reduction for this tested case, not a general 66.7% inference saving. Error frequency and monetary impact remain unmeasured.
