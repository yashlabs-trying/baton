# Actual candidate identity

Production code: `31b8a5e`; tag: `ff891ed`; source files unchanged. Secure bundle expected/actual SHA-256: `53796efe...fba818` before transfer; uploaded hash matched.

The live worktree was `C:/Users/yashs/baton-qual6-masi-live`; the GPU bundle was unzipped at `/root/baton-p1071`. The Linux binary was `bin/baton_p10.7_linux_amd64`. The profile copy for Arm E was a qualification-only configuration change (`backend_model: ""`); no production source was modified.

The GPU host did not support bwrap user namespaces; therefore no generated code ran on the GPU host. Generated code ran in the local WSL bwrap sandbox; all arms used the same local harness/sandbox and remote inference tunnel.
