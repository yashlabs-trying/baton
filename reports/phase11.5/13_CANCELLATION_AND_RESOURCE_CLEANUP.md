# Cancellation and resource cleanup

Existing cancellation tests pass: client disconnect cancels the upstream context and load accounting returns to zero. The secure local sandbox also demonstrates process cleanup for generated code. Real GPU cancellation, queued-request cancellation and slow-downstream cleanup remain **NOT TESTED**.
