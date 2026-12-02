# Actual GPU runtime identity

**NOT TESTED / NOT VERIFIED.** No GPU or serving process was authorized or contacted.

Expected profile: Qwen2.5-7B-Instruct-AWQ, vLLM 0.10.2, Hermes parser, OpenAI Chat, native, auto tool choice, template digest `cd8e9439...527f`, context 16384, temperature 0, seed 123, max_tokens 1024.

The runtime-identity gate remains mandatory. A matching YAML declaration is not evidence. The future run must record actual GPU, driver, CUDA, Python, vLLM version, model revision/weights, tokenizer, served template hash, parser flags, launch arguments and effective sampling settings.
