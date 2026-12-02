# Error contract and client compatibility

The taxonomy separates invalid client requests, unsupported capabilities, model-generated invalid tool calls, transient upstream failures, protocol failures, internal failures, budget exhaustion, interrupted streams and ambiguous execution.

Only model-generated invalid tool calls gained the no-retry header. Upstream 5xx and 429 semantics are unchanged. Streams that have already committed bytes cannot change HTTP status; they use the protocol's SSE error path. Baton records only that it did not deliver a call, not that no external application executed one.

The full matrix is in `evidence/error_contract_matrix.json`. Other SDKs and generic clients are NOT TESTED.
