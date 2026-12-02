# Filesystem and environment isolation

Filesystem: `/usr`, `/lib`, `/lib64`, `/bin` and `/etc/ld.so.cache` are read-only; only the disposable task workspace is mounted writable at `/workspace`; `/tmp` is tmpfs; `/proc` and `/dev` are private. The host home, production repositories, evidence, other task workspaces and the verifier source are not mounted.

Environment: `--clearenv`, then only `PATH=/usr/bin:/bin`, `HOME=/workspace`, `TMPDIR=/tmp`, `LANG=C.UTF-8`, `PYTHONHASHSEED=0`, `PYTHONDONTWRITEBYTECODE=1`. A synthetic canary was absent. API credentials are not inherited.

Evidence: S05, S06, S07, S08, S09, S10, S24, S27.
