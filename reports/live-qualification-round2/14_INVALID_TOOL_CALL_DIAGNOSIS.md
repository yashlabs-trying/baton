# Invalid tool call diagnosis

Round 1 trace: Haiku emitted two parallel calls; `get_time` arguments `{}` omitted required `city`.
- Baton returned 502 `schema_invalid` with tool id, name, `$.city`, code and `semantic_unverified`.
- Direct/LiteLLM delivered the invalid call; an agent would execute or reject later.
- Baton detected at the correct trust boundary and did not execute it.
- Error body is machine-readable but 502 suggests upstream failure; a 4xx/structured error would be more actionable.
- Round 2 corrective prompt (Baton route, Haiku) still produced an invalid call and Baton rejected again: 0/1 recovered in one attempt. This is model compliance, not gateway corruption.
