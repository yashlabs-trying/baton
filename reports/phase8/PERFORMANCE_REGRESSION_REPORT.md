# Performance regression report

Local WSL benchmarks (Linux, x/sys build-only substitution):
- Gateway no-tools: 161.1?161.8 ?s/op, 226 allocs (previous candidate 343.6 ?s median; host noise, no regression).
- Gateway tools: 214.5?234.9 ?s/op, 405 allocs.
- Gemini translate 1 MiB: 1.35?1.44 ms, 6,437 allocs; 
- OpenAI 4 MiB prepare fast path unchanged (14 allocs) by unit tests.
- Binary +0.22%; modules unchanged.
No material transparent-path regression. Absolute WSL numbers are noisy; compare relative.

