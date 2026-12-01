# Token and inference efficiency

## Q2 consumption (frozen, development-visible)

| Arm | Success | Total tokens | Tokens/success | Turns/success | Failed-token share |
|---|---:|---:|---:|---:|---:|
| Direct native | 52 | 221,529 | 4,260 | 8.17 | 65.8% |
| LiteLLM native | 82 | 197,648 | 2,410 | 4.87 | 42.6% |
| Baton native | 52 | 219,056 | 4,213 | 8.13 | 66.5% |
| Direct raw | 52 | 186,351 | 3,584 | 7.71 | 62.8% |
| Baton raw | 78 | 231,252 | 2,965 | 5.85 | 52.7% |
| Baton raw repair | 78 | 231,252 | 2,965 | 5.85 | 52.7% |

Definitions: total tokens include failed attempts; tokens/success divides by
verified successes; turns are model calls. Failed-token share is the fraction of
tokens spent on tasks that ultimately failed.

## Is a 10% inference-efficiency improvement supported?

**No.** The frozen Q2 H5 target failed on model calls. Baton raw uses fewer
tokens per success than native but more total tokens than direct raw because it
attempts more successful long tasks. This is a trade-off, not a 10% gain.

## Accounting coverage

- All Q2 arms have measured prompt/completion totals from the harness.
- Usage source is backend for direct raw; unknown for native/LiteLLM/Baton
  because the harness did not propagate the Baton header in Q2.
- Q3 live accounting is NOT TESTED.

## Formula status

Per-success time, cost and GPU-second metrics are **undefined** without Q3 GPU
and live data. No estimate is presented as measured.
