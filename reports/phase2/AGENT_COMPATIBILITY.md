# Phase 2 — Agent Compatibility

| Agent | Protocol | Status | Evidence |
|---|---|---|---|
| OpenCode 1.19.0 | OpenAI Chat | **VERIFIED (1 task)** | created/verified `hello.py` via Baton |
| Claude Code | Anthropic Messages | **PROTOCOL ONLY / BLOCKED** | client not installed; conformance tests pass |
| Codex CLI 0.164.0 | OpenAI Responses | **PROTOCOL ONLY / BLOCKED** | installed, not configured against Baton |
| Custom agent harness | OpenAI Chat | **VERIFIED** | 50 executable tasks, causal matrix |

## 1. OpenCode

The Phase 1 live run used llama.cpp CPU and Qwen2.5-0.5B; one trivial task was completed
and verified. A multi-task OpenCode suite has not been run. No claim of broad OpenCode
compatibility is made.

## 2. Claude Code

Not installed in the environment. The Anthropic adapter implements the minimum Messages
surface, but real Claude Code traffic often includes thinking/signature fields, token
counting, and Beta headers. Those are explicitly rejected or return 501 rather than
fabricated. Therefore Claude Code is **not verified**, and may be PARTIAL/UNSUPPORTED for
configurations requiring thinking signatures or count_tokens.

Configuration path when tested: point Claude Code's Anthropic base URL at Baton and set the
model alias to the served profile ID (or add it to `model.aliases`).

## 3. Codex

The CLI is installed but requires provider configuration and a live Responses-compatible
backend. The Responses adapter is stateless and rejects `previous_response_id`,
`store`, reasoning, and hosted tools. Codex compatibility is **not established** until a
real Codex run is captured and its required fields are verified.

## 4. Compatibility honesty

HTTP 200 is not compatibility. A client is VERIFIED only after real tasks complete with
independent verifiers. Today only OpenCode has that evidence, and only for one trivial
task.
