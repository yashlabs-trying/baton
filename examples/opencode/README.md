# OpenCode

`opencode.json` registers Baton as an OpenAI-compatible provider through
`@ai-sdk/openai-compatible`. Copy it to your project (or merge it into your
OpenCode config), export `BATON_TOKEN`, and select model
`baton/qwen2.5-0.5b-instruct`.

Tested: OpenCode 1.19.0 completed a task through Baton against
Qwen2.5-0.5B-Instruct on llama.cpp (`profiles/agents/opencode.yaml`). Change
the model id to match your Baton `model.id` or alias.
