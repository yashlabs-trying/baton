# GPU runtime and sandbox verification

GPU: NVIDIA RTX 2000 Ada Generation, 16,380 MiB VRAM, driver 595.112.07. Host: Ubuntu 24.04, Python 3.12.3, 48 CPUs, 251 GiB RAM.

Actual runtime: vLLM 0.10.2, torch 2.8.0+cu128, transformers 4.56.2, Qwen2.5-7B-Instruct-AWQ (`/root/qwen7b`), AWQ 4-bit, template SHA-256 `cd8e9439...527f` (matches the profile), Hermes parser, auto tool choice, max model length 16,384. Model weight revision was not pinned; this is a matched-runtime replication, not a byte-identical historical reproduction.

GPU-host bwrap smoke test failed: `Operation not permitted` creating namespaces. No generated code was executed on the host. The qualification architecture was changed to remote inference through an SSH tunnel plus the verified local WSL bwrap sandbox. S28 (harness-to-backend connectivity inside the sandbox) is not applicable; the tunnel worked, and generated code had no network.
