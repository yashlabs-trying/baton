# 21: Cross-model validation plan

The default policy for every unverified model is **no transformation**. The
goal is to learn which model-runtime pairs are sensitive, not to fill a
profile table.

Order, once the Qwen 2.5 7B result is in:

1. **Same model family, different runtime.** Qwen2.5-7B-AWQ on newer vLLM
   with `VLLM_ENFORCE_STRICT_TOOL_CALLING` on and off. This separates prompt
   effects from grammar effects. Then the same weights unquantized, to
   separate quantization effects.
2. **Neighbors.** Qwen2.5-Coder-7B-AWQ and Qwen3 (both have Baton model
   profiles or parsers), Llama-3.1-8B-AWQ, Hermes-3-8B-AWQ (profiles exist).
3. **Hosted** (paid; needs authorization): OpenAI, Anthropic, Gemini via
   AICredits. Hosted backends hide their runtime, so the most a hosted run
   can show is "this endpoint, on this date". No vLLM profile transfers to them.

Per pair: partitions A-style (multiline), E (escapes), F (general). Compare
original vs root-removed, one variable at a time. Report structural validity,
task success, and tokens per success separately.

Further variables to study later, one at a time and never shipped without
evidence: `additionalProperties:true`, schema-valued `additionalProperties`,
property order, description length, enums, unions, nullable, titles,
defaults and examples (this list comes from the directive's matrix).
