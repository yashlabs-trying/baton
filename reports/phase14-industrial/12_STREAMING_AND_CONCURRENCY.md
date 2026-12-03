# Streaming and concurrency

- Gateway package tests pass, including streaming/tool-call and cancellation cases.
- No live streaming load test or 500/1,000 concurrency run.
- Tool selection occurs before dispatch and does not buffer streams.
- Race testing not run (cgo/race unavailable in this environment).
