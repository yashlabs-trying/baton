# 03: The underlying problem

A tool schema does two jobs that usually travel as one object:

1. **Contract.** It defines which calls are executable. This must be exact.
2. **Instruction.** It is text (and sometimes a grammar) the model reads.
   This only has to work well for the model at hand.

Phase 9 shows a case where the most faithful contract text was the worst
instruction. Qwen2.5-7B-AWQ on vLLM 0.10.2, shown `"additionalProperties":
false` in the `<tools>` block, double-escaped newlines in 15 of 16 first
turns. Without that keyword it did so in 0 of 16.

Both outputs are schema-valid. `"def f():\\n    return 1"` and
`"def f():\n    return 1"` both satisfy `{"type":"string"}`. So **no validator
can catch this defect**. The only lever is the representation the model
sees. That is why the fix sits on the generation side, and why the
validation side has to stay exact: relaxing the instruction must not relax
the contract.

Where the newline goes wrong, per Phase 9: in the generated tokens. The HTTP
transport, gateway decoding and response parsing were all verified not to be
the stage. Baton therefore does not rewrite argument strings. A literal
backslash-n is legitimate data in regexes, Windows paths, JSON and source
code (partition E tests exactly this).
