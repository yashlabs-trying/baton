# Budget and spending

| Item | Value |
|---|---:|
| Authorized | ?70.00 |
| Planned dispatch cap | ?60.00 |
| Reserve | ?10.00 |
| Wallet before | ?200.00 |
| Wallet after | ?194.48 |
| Actual wallet delta | **?5.52** |
| Ledger reconciled cost | ?5.35 |
| Unreconciled conservative reservations | ?11.41 (historical; budget blocks conservatively) |
| Paid calls | ~720 model attempts incl. retries/clean rerun |

The controller refused no request for cap; all spend is under ?60. Provider-side wallet delta is the primary actual-cost check. Stale reservations were not released without evidence; they overstate remaining usage risk, not spend.
