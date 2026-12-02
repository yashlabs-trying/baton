# MASI enabled/disabled results

Historical: D 1/16, E 15/16; E +14 net wins, +87.5 pp, p=0.00049. E and F matched 15/16 and normalized effective inputs equal 16/16. MASI added no model call by itself; `turns` 32 vs 33 and physical attempts are recorded in `physical_attempts.jsonl`.

**Production caveat:** the frozen binary sets `ModelOverride=profile.BackendModel`, so `ForwardsRawBody` is false and MASI abstains on the real profile. E used a copy with `backend_model: ""`. This is a production activation defect; the scientific mechanism result is valid, production readiness is not.
