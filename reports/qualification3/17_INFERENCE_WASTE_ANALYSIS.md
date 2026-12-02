# Inference waste analysis

## Measured waste (Q2 tokens)

| Arm | Total | Success | Failed | Failed share |
|---|---:|---:|---:|---:|
| Direct native | 221,529 | 75,810 | 145,719 | 65.8% |
| LiteLLM native | 197,648 | 113,489 | 84,159 | 42.6% |
| Baton native | 219,056 | 73,336 | 145,720 | 66.5% |
| Direct raw | 186,351 | 69,279 | 117,072 | 62.8% |
| Baton raw | 231,252 | 109,410 | 121,842 | 52.7% |

Failed tasks consume **43?67%** of all tokens. This is the largest measured
waste category. It is mostly model/reasoning failure, not gateway overhead.

## Other waste

- Baton raw: 4 gateway errors and 26 extra successful-task tool calls in the
  sample; recovery/retry work is real.
- Repair: zero activations, so zero wasted repair work, but its maintenance cost
  is not justified by task benefit on this corpus.
- Repeated tool schemas and conversation history are re-sent each turn by
  design; no measured safe reduction exists.
- LiteLLM proxy: ~600 MB RSS and 20 ms/request, a gateway-specific waste not
  present in Baton.

## Upper bounds, not achieved savings

- Eliminating all failed-task tokens is not achievable; the model cannot be
  guaranteed to succeed.
- If every confirmed gateway-induced corruption were removed, the affected task
  ceiling is 4/160 on Q2 raw (2.5 pp), before accounting for recoverability.
- If the fast path were missed, full re-encode costs ~60 ms/4 MiB; avoiding it is
  already implemented, not future savings.

Do not sum overlapping categories.
