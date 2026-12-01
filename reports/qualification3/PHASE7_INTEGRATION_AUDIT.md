# Phase 7 integration audit — Stage A

## Repository state

- Phase 7 uncommitted work preserved as commit `b8bf927` on
  `feature/phase7-universal-compatibility`.
- Unified qualification branch/worktree created from that commit:
  `qualification/round3-unified`, production source `c30a255`.
- Qualification 2 branch/artifacts were not modified.

## Build, vet, tests

| Gate | Result | Evidence |
|---|---|---|
| `go build ./...` | pass | `evidence/deps.txt` |
| `go vet ./...` | pass | `evidence/vet.log` |
| `go test ./...` | pass (exit 0) | `evidence/test_all.log` |
| Race detector | pass, 5 packages | `evidence/race.log` |
| Targeted reliability/security suites | 127 pass, 0 fail, 6 skip | `evidence/reliability_security.log` |

Race required a Linux toolchain because no Windows C compiler is installed. The
run used Go 1.27 linux and a build-only substitution of the cached
`golang.org/x/sys v0.47.0` for the missing `v0.22.0` archive. `go.mod` was
restored immediately; the candidate source is unchanged. The substitution is
recorded in the evidence and bundle caveat.

## Dependencies

- Go modules: **28** (unchanged from Phase 7 and 6.6).
- No new third-party module.
- `cmd/gateway` package dependency count: 236 (Linux build; platform-dependent).
- Compatibility engine remains standard-library only; no LiteLLM/Python runtime
  dependency.

## Phase 7 result reproduction

| Metric | Phase 7 claim | Q3 reproduced |
|---|---:|---:|
| Unique providers | 105 | **105** |
| Definitions | 114 | **114** |
| Local compatibility cases | 798 | **798** |
| Passes | 796 | **796** |
| Explicit unsupported | 2 | **2** |
| Failures | 0 | **0** |
| New Go modules | 0 | **0** |
| Binary growth | +3.5% | **+3.6%** |
| Fuzz executions | ~1.27M | **1,184,626 in 60s** |
| 605-case conformance mismatches | 0 | **0** |

## Findings incorporated from Qualification 2

1. **Double-escaped tool content is a real Q2 transcript difference.** 24 tasks
   where Baton native had double-escaped arguments and LiteLLM had
   single-escaped; Baton succeeded 0/24, LiteLLM 23/24.
2. **The Q2 "LiteLLM normalizes JSON" explanation is not reproduced.** LiteLLM
   1.111.1, both direct and proxy, preserved the double-escaped arguments on a
   fixed upstream response. The exact request difference is removal of
   `content: null`; rendering that message with the pinned Qwen template is
   byte-identical (SHA-256 `181e9aba...`, 928 bytes both ways).
3. **A safe, opt-in repair now exists** for allowlisted tool/field content. It
   abstains on regexes, paths, doubled backslashes and non-target escapes.
4. **History encoding is now an explicit profile option** (`object` default,
   `encoded` experimental).
5. Q2's raw reliability defects (undeclared tool rejection, incomplete raw
   envelope) are not fixed by Phase 7; they remain in the GPU backlog.

## Audit conclusion

The unified candidate builds, vets, tests and races cleanly. The Phase 7 claims
reproduce. The Q2 causal explanation must be revised: the escaping difference is
real, but client-side LiteLLM normalization is not supported by the controlled
1.111.1 probe.
