# GPU activation checkpoint

**No GPU is authorized by this phase.** Local gates passed; GPU-host smoke and actual runtime identity are pending.

Required GPU: one NVIDIA GPU with at least 16 GB VRAM (Phase 9 class: RTX 4000 Ada 20 GB), 90-minute maximum. Estimated rental cost: provider quote required; no price is assumed. Required runtime: Linux with bwrap/prlimit/python3 and user namespaces, Qwen2.5-7B-Instruct-AWQ, vLLM 0.10.2, Hermes parser, template `cd8e9439...527f`, 16384 context.

Startup: extract bundle, verify SHA, run sandbox preflight, start vLLM, verify `/version`, template digest, parser flag, model revision; run A/B/D/E/F/G smoke; only then execute the paired 16-task causal block.

Minimum viable: historical 16 paired A/B/D/E/F/G, plus D/E fresh subset and escape controls if time. Stop on invalid delivered call, runtime mismatch, sandbox failure or credential exposure. Stop processes and terminate the instance through the provider; preserve and hash evidence first.
