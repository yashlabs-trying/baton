# Local verification

- `go build ./...` pass; `go vet ./...` pass.
- Full `go test ./...` exit 0 (WSL run with build-only x/sys substitution; go.mod unchanged).
- Race: compat, protocol, controlplane, reliability, gateway pass.
- ProviderBench LOCAL: 115 providers, 805 cases, 803 pass, 0 fail, 2 explicit unsupported; openai_responses 7/7; unique providers 106.
- 605 conformance: pass.
- Gemini schema audit: 1,000 schemas, 618 accepted, 382 rejected, no silent loss.
- Responses unit fixtures pass; live pending.
- Unknown-field protocol/config tests pass.
- Tool-error header tests pass.
