# Retry, recovery and cancellation

Local tests pass: transport failure is not retried by two layers (reported 6→3 physical requests in the covered case), failover stays within one budget, and cancellation releases the upstream context. No live GPU retry/cancellation timing was measured.
