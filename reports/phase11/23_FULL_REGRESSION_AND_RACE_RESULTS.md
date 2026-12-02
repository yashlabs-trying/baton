# Full regression and race results

| | Baseline `3c363a7` | Head |
|---|---|---|
| `go vet ./...` | clean | clean |
| `go test ./...` | 731 pass, 6 skip, 15 packages ok | — |
| `go test -race ./...` | — | **770 pass, 7 skip, 15 packages ok, 0 fail** |
| gofmt on changed files | — | clean (pre-existing drift in `internal/compat/proto_*.go` left untouched) |

39 more passing tests than baseline, covering the MASI binding, raw forwarding, session headers, the affinity table and keys, the pool, execution signals and placement, tenant isolation, attempt accounting, cancellation and non-streaming usage; the soak is opt-in. Defect-fix tests were each confirmed to fail on the previous code.

The provider-conformance test no longer rewrites `reports/phase7/` (set `BATON_WRITE_EVIDENCE=1` to regenerate deliberately).

Environment caveat: tests ran with the local module overlay described in report 01; the SQLite-backed storage tests ran against the `ncruces/go-sqlite3` shim, not `modernc.org/sqlite`. Re-run the suite with the original modules on a host that can reach the Go module proxy before release.

## End-to-end binary check

The real `cmd/gateway` binary was run with `evidence/scripts/e2e_baton.yaml` (two replicas, `cache_load`, agent headers, context observe, tenant isolation, MASI experimental) against two Python stdlib upstreams: 18 requests from 2 tenants × 3 sessions × 3 turns. Turns 2–3 were sticky 12/12; estimate sources progressed heuristic → anchored → calibrated; `cache_salt` was present and the last top-level member on 18/18 upstream bodies with exactly one value per tenant; per-replica metrics were exported (`evidence/e2e_binary_check.json`). This covers the `main.go` wiring that in-process tests do not.
