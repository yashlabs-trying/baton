# Championship readiness

## Gate status

| Gate | Status | Reason |
|---|---|---|
| No known critical security defect | PASS local | tests, race, fuzz; no external audit |
| Primary protocol tests pass | PASS local | 0/605 mismatches; 0/798 local fails |
| No unexplained gateway tool corruption | PASS tested corpus | no corruption observed |
| Live integrations accurately classified | PASS | 0 live claims |
| Agent non-inferiority vs competitors | NOT TESTED Q3 | Q2 parity vs direct, LiteLLM unexplained |
| Raw-path causal comparison valid | FAIL | direct-raw prompt parity and Q2 cause unresolved |
| Gateway efficiency reproducible | CONDITIONAL GO | local strong; WSL noise, needs quiet-host repeat |
| 10% inference-efficiency claim | FAIL | Q2 calls target missed |
| Recovery benefits/limits understood | CONDITIONAL GO | safety yes, natural benefit no |
| Context limitations documented | PASS | documented; pressure untested |
| Benchmark reproducible | CONDITIONAL GO | bundle/source hashes; Linux build caveat |

## Decision

**Do not proceed to the championship.**

The unified candidate is locally qualified and ready for an authorized live/GPU
block. The blocking items are experimental, not cosmetic: Q2 causality, Q3
live/GPU evidence, raw reliability, and a defensible efficiency claim.

## Authorization required

- Hosted API spend: $5 ceiling, explicit approval.
- GPU: 90-minute single-GPU window, explicit approval.
- No automatic rental or paid dispatch.
