# Archive checksum reconciliation

## Current release: independently reproduced, 5/5 byte-identical

All five GitHub draft archives match their generated SHA256SUMS. A separate
WSL build from the approved commit, with the same version tag present and
the checksum-verified official Go 1.26.11 Linux toolchain, reproduced every
archive byte for byte, including the Windows ZIP. Archive metadata, every
file and both binaries match. The workflow also independently built twice.

See `raw/publication/independent-build-comparison.json`,
`repro-tagged-SHA256SUMS` and the empty `repro-tagged-checksum-diff.txt`.
All packaged nonbinary files also match Git blobs at the approved commit.

## Historical launch hashes differ

The five historical values in ARTIFACT_VERIFICATION.md are preserved unchanged.
They do not match the new tagged release. This was investigated rather than
ignored:

1. An untagged build embeds main-module version
   `v0.0.0-20261205094952-cd5af0d6bfbc`.
2. The tagged build embeds `v0.3.0-rc.1`; revision, commit time, compiler and
   other build settings are identical. This expected metadata change alters
   binary and archive hashes. The behavior is documented in the
   [Go 1.24 release notes](https://go.dev/doc/go1.24#go-command).
3. Adding the tag to an isolated source copy produced archives exactly equal
   to the GitHub release assets. No published tag or product source was changed.
4. The independently reproduced untagged archives do **not** recover the
   historical hashes either. The original launch archives and full original
   archive environment were not supplied, so the remaining historical delta
   cannot be attributed byte by byte. It is not claimed to be only ZIP
   compression or only tag metadata. The older binaries TGZ in Downloads is
   a different earlier package and was not substituted for launch artifacts.

The current source-to-artifact integrity and reproducibility checks pass.
Exact forensic reconciliation with the historical archive bytes remains
unavailable. Downloaders must use the checksums attached to the current
release, not historical report values. Documentation now explicitly requires
matching tag context and archive tooling for reproduction.
