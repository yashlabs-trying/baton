# 08 — Release and live qualification

## Release mechanics (changed)

- `scripts/build_release.sh`: refuses a dirty tree (`ALLOW_DIRTY=1` overrides), stamps
  the commit, builds linux/amd64, linux/arm64, darwin/arm64 and windows/amd64 with
  `-trimpath -s -w`, and writes `SHA256SUMS` plus `BUILD_MANIFEST.txt`
  (`go version -m` for every binary).
- `scripts/verify.sh`: mod verify, build, vet, test and race over `./...`, with exit
  codes in `summary.txt`. `make verify`, `make release`, and `make race` now covers
  `./...`.
- Dockerfile: unchanged design (multi-stage, distroless static, nonroot); version
  `0.2.0-apex-rc1`. `.dockerignore` excludes reports, tools, tests, benchmarks and docs.
  The session journal path in `baton.docker.yaml` is `/app/data/baton.jsonl`.
  **Not built here:** the build stage runs `go mod download`, which is blocked in this
  sandbox.

## Required before calling this a release candidate (run on a networked machine)

```bash
git clone <bundle> baton && cd baton && git checkout baton-apex-rc1
scripts/verify.sh .verify                  # expect every step exit=0
go mod tidy && git diff --exit-code go.mod go.sum   # confirms the 4-line go.sum
make release                               # dist/ + SHA256SUMS + BUILD_MANIFEST.txt
docker build -t baton:apex-rc1 . && docker run --rm baton:apex-rc1 -version
python3 -I tools/apex/qualsmoke/qualsmoke.py --baton dist/baton-linux-amd64 --out smoke.jsonl
BATON_APEX_SOAK=30m BATON_APEX_ADVERSARIAL=10m BATON_APEX_SOAK_OUT=soak.jsonl \
  go test -run TestApexSoak -timeout 0 ./internal/gateway
```

## Local qualification smoke (`tools/apex/qualsmoke/qualsmoke.py`)

Python orchestrates; the product under test is the real `baton` binary. A recording
mock upstream counts physical calls and keeps the effective requests.

| Arm | Meaning | Executed here |
|---|---|---|
| A | direct to the mock | yes: 8/8 checks pass |
| B | LiteLLM original | no (needs a pinned litellm install) |
| C | Baton transparent | **no**: the binary cannot load YAML here |
| D | Baton tool catalog | **no** (same) |
| E | Baton generation (enforce, runtime vllm-0.10) | **no** (same) |
| F | D + E | **no** (same) |
| G | direct, with the equivalent intervention sent by the client | yes: 7/7 checks pass |

Checks per Baton arm: status, exactly one physical call, the catalog pruned and
reported (D/F), unchanged when off or below the minimum, restore sends the full
catalog, `response_format` forwarded and validated, the vLLM rule refuses before
dispatch, enforce rejects a non-conforming answer with exactly one call, and no
validation header on plain requests. The generated config keys were checked against
the config struct's YAML tags; one unknown key (`allowed_hosts`) was found and removed.
The Baton arms remain **unexecuted** until run with real dependencies.

## Independent live qualification (requires separate authorization; nothing spent)

| Workload family | Arms | Model/runtime | Size |
|---|---|---|---|
| Homogeneous large catalogs (k8 reference) | A, C, D, G | Qwen2.5-7B-AWQ, vLLM 0.10.2 | 24 tasks × 3 seeds |
| Ambiguous / multi-step catalogs (known weak) | A, D | same | 60 tasks |
| Structured generation (JA family) | A, C, E, G | same | 24 tasks |
| Transparent parity and cold/warm cache | A, B, C | same | 200 requests × 3 |
| Gemini name compatibility | C (Gemini provider) | Gemini Flash-Lite | 20 calls, digit/slash names |
| Sealed 42-task holdout | frozen candidate, all eligible arms | same | 42, run once, untouched until then |

Rough planning estimate, derived from the research per-episode figures (about 32k
tokens per episode with full catalogs, about 10.5k with k8): homogeneous
72 episodes × (3 full-catalog arms + 1 k8 arm) ≈ 7.7M prompt tokens; ambiguous
60 × 2 arms ≈ 3M; structured and parity < 0.5M. That is about 11M prompt tokens, much
of it prefix-cacheable, or roughly 6–10 GPU-hours on 1 × 24 GB GPU, plus a few US$
of Gemini Flash-Lite calls. Metrics
per 89: verified success, first-pass success, structural vs semantic validity,
provider-reported tokens (cached/uncached), physical calls, TTFT and completion
latency, and successes per million tokens and per 100 calls, including failures.

## Sealed holdout

Not opened. Only the commitment files' names were listed; their contents were never
read. They moved byte-identical into the history archive (SHA-256 verified).
