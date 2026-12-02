# Network and privilege isolation

`--unshare-net` is enforced. External connection fails with `Network is unreachable`; a host-local HTTP service fails with `Connection refused` from the sandbox. The inference harness retains its own authorized backend connectivity outside the sandbox.

Generated code runs as UID 1000 inside the user namespace, not host root, with `--cap-drop ALL`. `setuid(0)` fails (`OSError 22`). No Docker socket or host mount is exposed.

Evidence: S11, S12, S18, S19.
