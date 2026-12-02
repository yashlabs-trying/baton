# Sandbox architecture

Selected: **bubblewrap** on Linux. Alternatives considered: Docker/OCI and a custom namespace runner. Docker is available locally, but requires a pinned image/runtime and may not be usable inside every rented GPU container. bwrap reuses the host Python without an image, provides the required namespaces and has very low measured startup overhead. No Docker fallback is silently used; if bwrap is unavailable the harness fails closed.

Command shape: `prlimit --as=512MiB --nproc=64 --cpu=10 --nofile=64 -- bwrap --unshare-all --unshare-net --clearenv ... --ro-bind /usr ... --bind workspace /workspace --chdir /workspace /usr/bin/python3 -I -c <code>`.

The selected design is one primary implementation, not three competing sandboxes.
