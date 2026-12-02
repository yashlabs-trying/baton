# GPU host compatibility

Local WSL supports bwrap 0.11.1, `prlimit`, Python 3 and user/network namespaces. The rented GPU host may differ. Before any generated code runs, the host must execute:

`python3 benchmarks/claude_harness/qual2/sandbox.py` or the equivalent preflight command and confirm `sandbox-ok`, bwrap/prlimit presence, namespace permission, Python availability, network denial and workspace write.

If bwrap is unavailable or namespaces are denied, live coding-task execution is **BLOCKED**. Do not substitute host execution. Docker is a possible alternative only after an independently pinned image and smoke test; it is not a fallback in this harness.
