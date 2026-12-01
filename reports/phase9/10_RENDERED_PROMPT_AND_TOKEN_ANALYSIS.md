# Rendered prompt and token analysis

Pinned Qwen template:
- object history SHA `8cff269b...`, 964 B;
- encoded history SHA `17ede018...`, 973 B;
- null content == missing content SHA `181e9aba...`, 928 B.

Encoded vs object changes prompt bytes; null vs missing does not. No tokenizer token-ID capture exists for Q2; token-ID equality is unverified. Do not label reconstructed prompts as actual backend prompts.
