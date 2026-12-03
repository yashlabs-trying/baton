# Real GPU agent results

### Fresh 27-task matched block (same model, runner and tools)

| Arm | Success | Tokens in+out | Tokens/success | Turns | Tool calls | Wall s | Gateway errors |
|---|---:|---:|---:|---:|---:|---:|---:|
| baton_masi | 7/27 (25.9%) | 70637+11691 | 10091.0 | 96 | 70 | 270.3 | 2 |
| baton_off | 8/27 (29.6%) | 66841+8224 | 8355.125 | 94 | 68 | 267.6 | 4 |
| direct | 10/27 (37.0%) | 79875+9795 | 7987.5 | 104 | 78 | 278.9 | 0 |
| hist_baton_masi | 15/16 (93.8%) | 10564+1342 | 704.2666666666667 | 32 | 16 | 68.7 | 1 |
| hist_baton_off | 1/16 (6.2%) | 10778+1284 | 10778.0 | 32 | 16 | 70.5 | 2 |
| hist_direct | 1/16 (6.2%) | 10455+1235 | 10455.0 | 31 | 15 | 72.1 | 2 |
| hist_litellm | 1/16 (6.2%) | 11883+1392 | 11883.0 | 33 | 17 | 86.9 | 0 |
| litellm | 10/27 (37.0%) | 79875+9796 | 7987.5 | 104 | 78 | 237.2 | 0 |

- Direct and LiteLLM produced identical task outcomes (10/27) and nearly identical token counts.
- Baton-MASI 7/27 and Baton-off 8/27 are **not** an improvement. Baton had 4 unique losses to Direct, 1 unique win, 6 both-success and 16 both-failure.
- Two Baton-MASI turns ended with a 502 backend EOF; four Baton-off runs did. This intermittent connection failure is the clearest gateway defect observed.
- The 27-task block is development/calibration, not a sealed holdout. It does show that the model can solve a meaningful portion (37% Direct), unlike the earlier general/escape floors.
- No direct-transformed control was run; MASI is isolated only by Baton-off, not by a direct equivalent transformation.
