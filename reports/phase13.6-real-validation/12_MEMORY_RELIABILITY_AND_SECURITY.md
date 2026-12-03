# Memory, reliability and security

- Client-disconnect probe: first streamed chunk at 935 ms (Direct) and 642 ms (Baton); after close, `vllm:num_requests_running=0` and `waiting=0`. No lingering GPU work was observed at that instant.
- Gateway unit tests (Linux test binary): client cancellation reaches upstream in **1 ms** streaming and non-streaming; FIFO admission, bounds and regeneration guard pass.
- **Concern C (FIFO head-of-line):** live mixed-workload admission was not rerun in this campaign. Prior local evidence showed 1 MiB requests can wait behind large requests; medium-request p99 must be measured before redesign. No architecture change was made.
- **Concern B (regeneration determinism):** the suppression unit test passes. Live G5 was not run; temperature 0 + seed is not treated as a universal determinism guarantee. Keep experimental.
- Security: generated code ran only in the WSL Bubblewrap sandbox; tools had no credentials; no generated code inherited AICredits/Composio/SSH secrets. The GPU pod did not support the sandbox; inference and code execution were separated.
- Reliability defect: intermittent Baton 502 `backend_unreachable`/EOF occurred on 6 fresh runs and 1 historical run. Direct/LiteLLM did not show it. This is a confirmed gateway reliability weakness.
- Pod termination: **NOT CONFIRMED**. Services are stopped and GPU memory is 1 MiB, but billing may continue until the user terminates the instance.
