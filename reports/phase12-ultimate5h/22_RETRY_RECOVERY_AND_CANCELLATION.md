# Retry, recovery and cancellation

Prior local tests pass: transport failure is not retried by two layers (reported 6?3 physical requests in the covered case), failover stays within one budget, cancellation releases upstream context. No live GPU retry/cancellation timing.
