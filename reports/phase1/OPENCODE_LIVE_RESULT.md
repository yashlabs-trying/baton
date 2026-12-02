# Live OpenCode Compatibility Result

Date: 2026-11-29.
Agent: OpenCode 1.19.0 (Windows executable, launched from WSL interop).
Gateway: Baton Phase 1, raw path, `strict_full`.
Backend/model: llama.cpp server 0.3.38 + Qwen2.5-0.5B-Instruct Q4_K_M, CPU, 4 threads.
Context: 16384 tokens (first attempt at 4096 failed before generation because OpenCode's
prompt was 8242 tokens).

## Task

> Create a file named `hello.py` whose only line is: `print("hello")`. Use the tools
> available to you.

## Result

- OpenCode issued 3 streaming requests through Baton.
- Baton validated and delivered 1 tool call (tool `write`, file `src/hello.py`).
- OpenCode created `src/hello.py`:
  ```
  print("hello")
  ```
- `python src/hello.py` printed `hello`.
- OpenCode then produced a final text message and exited `0`.
- Gateway metrics: 3 requests, 1 valid tool call, 0 invalid calls, 0 gateway errors.
- Token metrics are 0 because the llama.cpp streaming path does not report usage.

## What this proves

- OpenCode's OpenAI-compatible provider configuration works against Baton.
- Real OpenCode tool schemas (not the custom harness schemas) are accepted.
- The gateway's raw rendering + Hermes parsing + schema validation + transactional
  commit path works with a real agent.
- The first run also demonstrated a real backend failure mode: with a 4096-token
  backend context, OpenCode's 8242-token prompt was rejected by llama.cpp and the
  gateway returned a typed error rather than a truncated/invalid tool call.

## What this does not prove

- Only one trivial task was run with a 0.5B model; this is not a coding benchmark.
- No comparison against direct llama.cpp or vLLM was performed.
- OpenCode may issue several requests per turn (title generation, etc.); this run had 3.
- Context-length enforcement is not done by Baton; the backend rejected the oversized
  prompt. A tokenizer-aware admission check remains future work.
