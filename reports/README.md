# Reports and evidence

Everything Baton claims publicly is backed by a file in this directory. Reports
are records: they are added to, never rewritten after the fact, and they keep
failed experiments and discarded runs with the reason. Newest first:

| Directory | What it is | Build measured |
|---|---|---|
| [`launch/`](launch/) | public-release preparation: audits, installation and Docker verification, artifacts, claims, go/no-go | `0.3.0-rc.1` |
| [`release-candidate/`](release-candidate/) | release-candidate fixes, regression gate, remaining limitations, allowed claims | `0.3.0-rc.1` |
| [`final-qualification/`](final-qualification/) | **live GPU qualification**: agent tasks (A–F), competitive latency/throughput, cache, tool selection, reliability; raw data in `raw/` | `0.2.0-ascension-fq` (`21cfcbb`, Go code = `4433b7e`) |
| [`ascension/`](ascension/) | gateway-only competitive benchmark, profiling, research and the qualification design | `0.2.0-ascension-p1` |
| [`apex-closure/`](apex-closure/) | network fault matrix pre-registration, verification closure | Apex |
| [`apex-final/`](apex-final/) | engineering verdict, architecture, performance, reliability reports | Apex |
| [`operation-apex/`](operation-apex/) | source audit, simplification, verification and stability | Apex |

Which numbers may be quoted, and how: `release-candidate/CLAIMS_ALLOWED.md`
(supersedes `final-qualification/CLAIMS_ALLOWED.md`). The public summary of
all results is [`docs/benchmarks/`](../docs/benchmarks/README.md).

## Paths that changed after a report was written

Reports keep the paths that were true when they were written. Since then:

| Old path | Current path |
|---|---|
| `scripts/apex_final_verify.sh` | `scripts/release_gate.sh` |
| `configs/baton_lab_*.yaml`, `configs/litellm_lab.yaml`, `configs/phase12*`, `configs/phase136_*`, `configs/pod*.yaml` | `research/lab-configs/` |
| `configs/phase14-tool-catalog.example.yaml` | `configs/tool-catalog.example.yaml` |
| `scripts/phase15_*.sh`, `scripts/phase66_manifest.py`, `scripts/wsl.sh` | `research/scripts/` |
| `benchmarks/agent`, `analysis`, `claude_harness`, `phase13_6`, `phase13_7` | `research/benchmarks/` |
| `docs/research/*` | `research/notes/` |
| `docs/ARCHITECTURE.md`, `PARSER_SPEC.md`, `STREAMING_SPEC.md`, `AGENT_IR_SPEC.md`, `THREAT_MODEL.md`, `MODEL_AWARE_SCHEMA_INTELLIGENCE.md`, `docs/adr/` | `docs/architecture/` (`overview.md`, `parser.md`, `streaming.md`, `agent-ir.md`, `threat-model.md`, `schema-intelligence.md`, `adr/`) |
| `docs/CONFIGURATION.md` | `docs/configuration/reference.md` |
| `docs/OPERATIONS.md` | `docs/deployment/operations.md` |
| `docs/KNOWN_LIMITATIONS.md` | `docs/known-limitations.md` |
| `docs/DEPENDENCIES.md`, `MODEL_PROFILE_SPEC.md`, `PROTOCOL_COMPATIBILITY.md` | `docs/reference/` (`dependencies.md`, `model-profiles.md`, `protocol-compatibility.md`) |
| `docs/REPRODUCTION.md` | `research/notes/REPRODUCTION_PHASES.md` (current guide: `docs/benchmarks/reproducibility.md`) |

Older phase reports (Phases 1–14) and prebuilt binaries were moved out of the
source tree in Operation Apex. They are preserved byte-for-byte in the
pre-Apex snapshot (git tag `apex-baseline` in that bundle); the evidence
archive's `HISTORY_SHA256SUMS` lists every moved file.
