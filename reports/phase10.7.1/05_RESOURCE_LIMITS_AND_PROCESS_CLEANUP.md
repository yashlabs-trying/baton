# Resource limits and process cleanup

Limits: 512 MiB address space, 64 processes, 10 CPU seconds, 64 open files, 12-second wall deadline, 64 KiB combined stdout/stderr. A 1 GiB allocation fails; excessive process creation fails; infinite execution raises `SandboxTimeout`; oversized output raises `SandboxOutputLimit`.

A background `sleep 9876` launched inside the sandbox left no host match after sandbox exit. `--die-with-parent`, a new session, PID namespace and process-group kill on timeout provide cleanup. Longer soak and cancellation testing remain desirable before production use.
