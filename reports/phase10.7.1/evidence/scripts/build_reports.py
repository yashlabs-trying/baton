from pathlib import Path

out = Path(r"C:\Users\yashs\baton-qual6-masi-live\reports\phase10.7.1")
out.mkdir(parents=True, exist_ok=True)
R = {}

R["00_EXECUTIVE_VERDICT.md"] = """# Executive verdict

**READY FOR GPU AUTHORIZATION — HOST VERIFICATION PENDING.**

The benchmark harness vulnerability is fixed locally. Generated Python is now executed only through bubblewrap 0.11.1 with a cleared environment, private mount/PID/network namespaces, a read-only system runtime, a writable disposable workspace, `--cap-drop ALL`, and `prlimit` resource limits. There is no unrestricted fallback: if bwrap/prlimit/python3 is unavailable, `agent_runner.py` exits before any task.

Independent adversarial tests: 29/30 pass; S28 (live harness-to-backend connectivity) is not testable without GPU and is explicitly NOT TESTED. End-to-end mock harness replay passes with a generated file and independent verifier. Production source remains identical to `31b8a5e`; only benchmark infrastructure, tests and reports changed.

No GPU was activated and no hosted spend occurred. The GPU host must pass the same sandbox smoke test before any generated code is executed.
"""

R["01_EXECUTION_BOUNDARY_AUDIT.md"] = """# Execution boundary audit

Trusted: `agent_runner.py` inference loop, OpenAI client, `qual2_tools.py`, workspace initialization, `verifier.py` grading logic and result collection.

Untrusted: model-generated tool arguments, generated files, generated Python, process output.

Execution paths found in qual2:

- tool writes/reads: `agent_runner.execute_tool` → `safe_path` → workspace only;
- generated-code execution: `verifier.verify` file_function → `sandbox.run_python` → `prlimit` → bubblewrap → `/usr/bin/python3 -I`;
- grading: trusted verifier reads files after sandbox completion; it does not rely on model stdout.

No other generated-code subprocess path exists in the qual2 harness. Phase 6.5 scripts are outside the qualification harness.
"""

R["02_SANDBOX_ARCHITECTURE.md"] = """# Sandbox architecture

Selected: **bubblewrap** on Linux. Alternatives considered: Docker/OCI and a custom namespace runner. Docker is available locally, but requires a pinned image/runtime and may not be usable inside every rented GPU container. bwrap reuses the host Python without an image, provides the required namespaces and has very low measured startup overhead. No Docker fallback is silently used; if bwrap is unavailable the harness fails closed.

Command shape: `prlimit --as=512MiB --nproc=64 --cpu=10 --nofile=64 -- bwrap --unshare-all --unshare-net --clearenv ... --ro-bind /usr ... --bind workspace /workspace --chdir /workspace /usr/bin/python3 -I -c <code>`.

The selected design is one primary implementation, not three competing sandboxes.
"""

R["03_FILESYSTEM_AND_ENVIRONMENT_ISOLATION.md"] = """# Filesystem and environment isolation

Filesystem: `/usr`, `/lib`, `/lib64`, `/bin` and `/etc/ld.so.cache` are read-only; only the disposable task workspace is mounted writable at `/workspace`; `/tmp` is tmpfs; `/proc` and `/dev` are private. The host home, production repositories, evidence, other task workspaces and the verifier source are not mounted.

Environment: `--clearenv`, then only `PATH=/usr/bin:/bin`, `HOME=/workspace`, `TMPDIR=/tmp`, `LANG=C.UTF-8`, `PYTHONHASHSEED=0`, `PYTHONDONTWRITEBYTECODE=1`. A synthetic canary was absent. API credentials are not inherited.

Evidence: S05, S06, S07, S08, S09, S10, S24, S27.
"""

R["04_NETWORK_AND_PRIVILEGE_ISOLATION.md"] = """# Network and privilege isolation

`--unshare-net` is enforced. External connection fails with `Network is unreachable`; a host-local HTTP service fails with `Connection refused` from the sandbox. The inference harness retains its own authorized backend connectivity outside the sandbox.

Generated code runs as UID 1000 inside the user namespace, not host root, with `--cap-drop ALL`. `setuid(0)` fails (`OSError 22`). No Docker socket or host mount is exposed.

Evidence: S11, S12, S18, S19.
"""

R["05_RESOURCE_LIMITS_AND_PROCESS_CLEANUP.md"] = """# Resource limits and process cleanup

Limits: 512 MiB address space, 64 processes, 10 CPU seconds, 64 open files, 12-second wall deadline, 64 KiB combined stdout/stderr. A 1 GiB allocation fails; excessive process creation fails; infinite execution raises `SandboxTimeout`; oversized output raises `SandboxOutputLimit`.

A background `sleep 9876` launched inside the sandbox left no host match after sandbox exit. `--die-with-parent`, a new session, PID namespace and process-group kill on timeout provide cleanup. Longer soak and cancellation testing remain desirable before production use.
"""

R["06_TRUSTED_VERIFIER_INTEGRITY.md"] = """# Trusted verifier integrity

The verifier remains outside the sandbox. Generated Python cannot see or modify `verifier.py` (S07). A generated file that prints `PASS` but returns the wrong value is rejected (S21). The verdict is derived by the trusted process from actual file content/behavior, never from model statements or stdout.

For `file_function`, the only untrusted execution is the bounded sandbox subprocess; its output is parsed as JSON and compared with the frozen expected functions. Other verifier kinds read files directly in the trusted process and do not execute generated code.
"""

R["07_ADVERSARIAL_SANDBOX_RESULTS.md"] = """# Adversarial sandbox results

`evidence/adversarial_test_results.jsonl`: **29 pass, 1 not tested, 0 fail**.

Passing: normal execution, valid multiline task, required read/write, env canary absent, host file and verifier inaccessible, other workspace inaccessible, path traversal and symlink escape blocked, external and host-local network blocked, process/memory limits, timeout, output bound, background start, non-root, no privilege escalation, fail-closed, fake PASS rejection, cross-task/parallel isolation, host mount invisible, PID namespace, startup-failure classification, credential isolation, identical-arm sandbox, missing-prerequisite block.

S28 (harness can reach its authorized inference backend) is **NOT TESTED** because no GPU/backend was authorized.
"""

R["08_END_TO_END_HARNESS_VERIFICATION.md"] = """# End-to-end harness verification

Deterministic mock inference replay: one task generated `a.py`, the verifier executed it inside bwrap, and the harness recorded `success=true`, `reason="functions matched"`, `sandbox_status="ok"`, 2 turns, 1 tool call (`evidence/harness_replay_results.jsonl`).

This proves the secured path works end to end with a trusted verifier. It does not prove a real model outcome, MASI benefit or GPU compatibility. Historical model-response replay remains a GPU-host preflight item.
"""

R["09_EXPERIMENTAL_FAIRNESS.md"] = """# Experimental fairness

All arms use the same `agent_runner.py`, `verifier.py`, sandbox implementation, resource limits, workspace initialization and task manifests. No arm-specific sandbox policy exists. The sandbox is applied to generated-code verification, not selectively to Baton or LiteLLM.

Task manifests are hash-pinned; no task content or expected outcome was changed. Any sandbox-induced failure is classified by `sandbox_status` rather than silently counted as an intelligence failure.
"""

R["10_SANDBOX_PERFORMANCE_OVERHEAD.md"] = """# Sandbox performance overhead

Local WSL measurements: cold preflight 44.6 ms; sandbox Python median 41.4 ms over five runs; trusted host Python median 30.2 ms; median sandbox overhead ~11.2 ms per execution. This is a local generated-code verification cost, not model inference time. It is applied identically to all arms.

The capture proxy buffers responses and must not be used for native streaming latency. Gateway/inference timing remains separate.
"""

R["11_GPU_HOST_COMPATIBILITY.md"] = """# GPU host compatibility

Local WSL supports bwrap 0.11.1, `prlimit`, Python 3 and user/network namespaces. The rented GPU host may differ. Before any generated code runs, the host must execute:

`python3 benchmarks/claude_harness/qual2/sandbox.py` or the equivalent preflight command and confirm `sandbox-ok`, bwrap/prlimit presence, namespace permission, Python availability, network denial and workspace write.

If bwrap is unavailable or namespaces are denied, live coding-task execution is **BLOCKED**. Do not substitute host execution. Docker is a possible alternative only after an independently pinned image and smoke test; it is not a fallback in this harness.
"""

R["12_PRODUCTION_CANDIDATE_INTEGRITY.md"] = """# Production candidate integrity

Production source is unchanged from `31b8a5e`; the qualification tag is `ff891ed`. `git diff 31b8a5e ff891ed` is empty for `internal/`, `cmd/`, `profiles/`, `configs/`, `go.mod` and `go.sum`.

Changes are confined to benchmark infrastructure (`benchmarks/claude_harness/qual2`), tests/evidence and reports. The frozen Linux gateway binary is hash-recorded. No MASI transformation, validator, adapter, regeneration, SDK retry or transport change was made.
"""

R["13_UPDATED_GPU_BUNDLE_MANIFEST.md"] = """# Updated GPU bundle manifest

Bundle path, size, SHA-256, source/harness commits and included components are recorded in `evidence/gpu_bundle_manifest.json` and `evidence/bundle_sha256.json` after creation. The previous `baton-phase10.7-bundle.zip` is preserved.

The bundle excludes `.git`, credentials, SSH keys and personal files. It includes the secured harness, sandbox, smoke/adversarial scripts, capture proxy, frozen manifests/hypotheses, binary and runbook.
"""

R["14_GPU_ACTIVATION_CHECKPOINT.md"] = """# GPU activation checkpoint

**No GPU is authorized by this phase.** Local gates passed; GPU-host smoke and actual runtime identity are pending.

Required GPU: one NVIDIA GPU with at least 16 GB VRAM (Phase 9 class: RTX 4000 Ada 20 GB), 90-minute maximum. Estimated rental cost: provider quote required; no price is assumed. Required runtime: Linux with bwrap/prlimit/python3 and user namespaces, Qwen2.5-7B-Instruct-AWQ, vLLM 0.10.2, Hermes parser, template `cd8e9439...527f`, 16384 context.

Startup: extract bundle, verify SHA, run sandbox preflight, start vLLM, verify `/version`, template digest, parser flag, model revision; run A/B/D/E/F/G smoke; only then execute the paired 16-task causal block.

Minimum viable: historical 16 paired A/B/D/E/F/G, plus D/E fresh subset and escape controls if time. Stop on invalid delivered call, runtime mismatch, sandbox failure or credential exposure. Stop processes and terminate the instance through the provider; preserve and hash evidence first.
"""

R["15_FINAL_READINESS_VERDICT.md"] = """# Final readiness verdict

**READY FOR GPU AUTHORIZATION — HOST VERIFICATION PENDING.**

Answers:

1. The harness executed generated Python with inherited env, host filesystem and network.
2. Only qual2 `verifier.verify` file_function executed generated code; tool file operations were workspace-confined.
3. Selected bubblewrap with prlimit.
4. bwrap gives actual OS namespaces with low overhead and no image dependency; Docker remains a host-specific alternative.
5. Network isolation is enforced locally (unreachable/refused).
6. No inherited environment canary reached generated code.
7. Host credentials are not mounted or inherited.
8. Workspace traversal and symlink escapes fail.
9. Generated code cannot see or modify the trusted verifier.
10. Other task workspaces are inaccessible.
11. CPU/memory/process/time limits are enforced locally.
12. Process count is bounded; background processes did not survive.
13. Timeout is enforced.
14. Cleanup was verified for a background sleep.
15. Fabricated PASS output does not determine the verdict.
16. All arms use identical sandbox policy.
17. Historical verifier outcomes were not replayed live; the mock end-to-end path passed.
18. Sandbox overhead is ~11.2 ms per local execution.
19. No task was found incompatible; live host compatibility remains untested.
20. The harness fails closed when the sandbox is unavailable.
21. Production gateway source is byte-identical to `31b8a5e`.
22. Task manifests remain hash-pinned and unchanged.
23. GPU host requires bwrap/prlimit/userns/Python and a smoke test; actual runtime identity must be verified.
24. Bundle hash is in `evidence/bundle_sha256.json`.
25. Ready for authorized GPU activation after host smoke; not ready to claim MASI effectiveness.

No GPU was used, no hosted spend occurred, MASI remains disabled and no championship is initiated.
"""

R["README.md"] = """# Phase 10.7.1 secure benchmark execution

Local sandbox engineering and adversarial verification. Live GPU execution was not authorized. Start with `00_EXECUTIVE_VERDICT.md`, `02_SANDBOX_ARCHITECTURE.md`, `07_ADVERSARIAL_SANDBOX_RESULTS.md`, `14_GPU_ACTIVATION_CHECKPOINT.md`, and `15_FINAL_READINESS_VERDICT.md`.
"""
for name, body in R.items():
    (out / name).write_text(body, encoding="utf-8", newline="\n")
print(len(R), "reports")
