# Public installation test

## Draft archive verification

All seven assets were downloaded through authenticated GitHub release access.
All five archive hashes match the generated SHA256SUMS, and the manifest
identifies the approved commit and Go 1.26.11. Every archive contains both
executables, license, README, changelog, public configs, profiles and the
quick-start mock. No research/reports/Git history or unrelated lab artifacts
are packaged. Detailed hashes are in `raw/publication/assets.json`.

The generated hashes differ from the historical launch hashes. An independent tagged build reproduced all five draft archives byte for
byte, including ZIP. See CHECKSUM_RECONCILIATION.md for the verified tag
metadata difference and the remaining limit on historical archive comparison.

## Linux/AMD64 under WSL

Extracted the draft Linux archive into a clean directory. Both `baton -version`
and `batonctl version` report 0.3.0-rc.1, the full approved commit, the release
commit timestamp and Go 1.26.11. The bundled quick-start smoke passed 16/16:
normal response, streaming, valid tool call, streamed tool call, invalid tool
call delivered and flagged, missing-token 401, unknown-model 400, readiness,
metrics, models, upstream-down 502 with not-dispatched header, readiness 503
when upstream is down, clean SIGTERM exit, token absent from logs, invalid-output
log and request-failure log. See `raw/publication/linux-smoke.txt`.

## Windows/AMD64

The ZIP was extracted and the binary build metadata confirms the intended
version, commit and compiler. Starting `baton.exe -version` failed with
WinError 4551: an Application Control policy blocked the file. The same
result occurred outside the sandbox. No policy was disabled or bypassed.
Native Windows responses and graceful shutdown are therefore UNVERIFIED.
macOS and ARM64 native execution are also UNVERIFIED.

## Anonymous public installation: PASS

After publication, all seven release assets were downloaded into a separate
clean directory using unauthenticated HTTPS requests. Every asset returned
HTTP 200 and matched the verified draft bytes; all five SHA256SUMS entries
passed. The release page returned HTTP 200 without authentication.

The downloaded Linux/AMD64 archive was extracted into another clean directory.
Its version identity matched, and all 16 bundled quick-start smoke checks
passed again. Raw evidence: `public-download.json`, `public-sha256.txt`,
`public-version.txt`, `public-smoke.txt` in `raw/publication/`.

The owner approved Linux/WSL as the installation gate after the Windows host
policy blocked execution. This approval does not turn Windows into a tested
native platform; its limitation remains explicit.
