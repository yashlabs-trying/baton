# Python (OpenAI SDK)

Any code that uses the OpenAI Python SDK works with Baton by changing
`base_url` and `api_key`; nothing else.

```bash
pip install -r examples/python/requirements.txt
BATON_TOKEN=dev-token python examples/python/chat.py
```

Expected output (with the quick-start mock):

```
non-streaming: Hello from the mock upstream. You said: Say hello in five words.
streaming:    Hello from the mock upstream. You said: Say hello in five words.
```

Verified with `openai` 3.63.0; the code uses only `chat.completions.create`,
which every 1.x+ release provides. `api_key` is Baton's client token, never
the upstream key.
