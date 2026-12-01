# Tool validation error contract

Existing body retains tool id, name, `$.city`, violation code and `semantic_unverified`. Added headers on pre-delivery outcome failures:
`X-Baton-Error-Category: model_tool_call`, `X-Baton-Tool-Call-Executed: false`, `X-Baton-Corrective-Inference: allowed`, `X-Baton-Error-Code`, `X-Baton-Tool-Call-Id`, `X-Baton-Tool-Name`.

Status remains 502 because this is model-generated upstream output, not a client 4xx. `Retryable` remains false to prevent uncontrolled SDK retry amplification. Never invent a missing argument; never execute the invalid call. `X-Request-ID` provides correlation.
