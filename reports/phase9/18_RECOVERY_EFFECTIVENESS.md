# Recovery effectiveness

Q2 repair 78/78, 0 fixes/0 regressions. Live Round 2 corrective Haiku attempt still produced invalid call (0/1 recovered). Structured error metadata is present, but SDK retries 502 (3 attempts), increasing work. Recommendation: 4xx/typed error, bounded harness retry, never invent arguments. Keep recovery opt-in; consider removing inert repair if GPU confirms no benefit.
