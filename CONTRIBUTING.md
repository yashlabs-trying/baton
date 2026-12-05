# Contributing to Baton

Thank you for helping. Baton is small on purpose, and its value depends on
every claim being backed by a test or a measurement. This guide explains how
to work on it so that stays true.

## Ways to contribute

- **Bug reports** — use the *Bug report* issue template. Include the version
  (`baton -version`), your config with secrets removed, the request id and the
  relevant log records.
- **Benchmark reports** — results on hardware, models or inference servers we
  have not measured are among the most useful contributions, including results
  where Baton does worse. Use the *Benchmark report* template.
- **Integration reports** — a framework or server working (or not) behind Baton.
- **Documentation fixes** — typos, unclear steps, commands that did not work for you.
- **Code** — for anything beyond a small fix, open an issue first so we can
  agree on the approach before you invest time.

Security issues: do **not** open a public issue; see [SECURITY.md](SECURITY.md).

## Development setup

Requirements: Go 1.24+ (the `go` command fetches the pinned `toolchain go1.26.11`
automatically), Python 3
(standard library only, for the mock upstream, BatonBench and chart tools),
`make`, and optionally Docker.

```bash
git clone https://github.com/yashlabs-trying/baton && cd baton
make build                   # bin/baton, bin/batonctl
make test                    # unit and integration tests
make verify                  # module verification, build, vet, tests, race detector
gofmt -l $(git ls-files '*.go' | grep -v '^research/')   # must print nothing
```

Run the quick start against your build to check behaviour end to end:
[docs/getting-started/quickstart.md](docs/getting-started/quickstart.md).

## Repository layout

| Path | Contents |
|---|---|
| `cmd/gateway`, `cmd/gatewayctl` | the `baton` and `batonctl` binaries |
| `internal/` | all product code ([architecture](docs/architecture/overview.md)) |
| `configs/`, `profiles/`, `examples/` | shipped configuration, model profiles, tested examples |
| `tests/` | fixtures, conformance and integration tests |
| `tools/` | test and verification harnesses used by tests and the release gate |
| `benchmarks/` | BatonBench, mocks, differential harness, chart generator |
| `scripts/` | build, release and verification scripts |
| `docs/` | user documentation |
| `reports/` | evidence behind published claims — never edited after the fact |
| `research/` | lab configurations, notes and harnesses from earlier phases |

## Rules for changes

- **No behaviour without a test.** Bug fixes include a test that fails
  without the fix. Parser, schema and protocol changes need fixtures; if they
  touch untrusted input, consider a fuzz target (`go test -fuzz`).
- **Keep the hot path lean.** Changes to `internal/gateway`, `internal/parser`,
  `internal/protocol` or `internal/backend` should come with `make bench`
  results before and after. Significant changes are checked by the release
  gate's pre-registered thresholds.
- **No new dependencies** without discussion. Baton has one third-party Go
  module; that is a feature.
- **New features are off by default** unless they are part of the core
  contract, and experimental ones are documented in
  [docs/reference/experimental-features.md](docs/reference/experimental-features.md)
  with their evidence and limits.
- **Configuration is strict.** New keys need a default in
  `controlplane.Default()`, validation in `Config.Validate`, and an entry in
  [docs/configuration/reference.md](docs/configuration/reference.md).
- **No content in telemetry.** Logs and metrics must never contain prompts,
  completions, tool arguments or credentials.
- **Claims need evidence.** Performance or correctness claims in docs must
  link to raw data in `reports/` and state hardware, model, versions,
  concurrency and sample size. Never present gateway-only (mock upstream)
  numbers as inference performance.
- **Don't rewrite history in `reports/`.** Add new evidence; don't edit old
  results, including failed ones.

## Pull requests

- One logical change per PR, with a description of what and why, and how you
  tested it. The PR template has a checklist.
- CI must pass: formatting, vet, build, tests, race detector, release
  artifact verification and the container smoke test.
- Add an entry to `CHANGELOG.md` for user-visible changes.
- Commit messages: imperative subject line (≤ 72 characters), body explaining why.

## License

Baton is licensed under the [Apache License 2.0](LICENSE). By submitting a
contribution you agree that it is licensed under the same terms (section 5 of
the license).

## Conduct

Participation is governed by the [Code of Conduct](CODE_OF_CONDUCT.md).
