# Artifact and source integrity

Verified hashes:

- bundle `2689cf5b...d9148e8e`: match; `git bundle verify` ok; head `292a69e`.
- patches `7e52535d...82d2a53`: match; 14 ordered patches.
- reports `3f56ab57...0ad5a`: match; 72 files, 0 differences against patched `reports/phase11`.

The bundle's `3c363a7` baseline is tree-equivalent to our `49bc1ec` Phase 10.7 worktree except two generated `__pycache__` files. The patch series applied cleanly. Reports archive was not duplicated into a second mutable tree.
