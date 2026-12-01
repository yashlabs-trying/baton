# Tool error and SDK retry behavior

Local mock returned a parallel call with `get_time` missing `city`. Baton returned 502 `schema_invalid` with tool id/name/path, executed=false and corrective-inference headers.

OpenAI Python SDK with `max_retries=2` made **3 upstream attempts** (mock hits = 3). Therefore Baton's internal non-retryable metadata does not stop SDK retry amplification. Recommendation: return a client-actionable 4xx (e.g., 422) for model-tool-call validation, or use an error class the SDK does not retry. This is a P0 reliability fix.
