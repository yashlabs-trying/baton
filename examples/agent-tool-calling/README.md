# Agent tool-calling loop

A minimal agent: declare a tool, execute the model's call, return the result,
print the answer. It also shows the client side of Baton's default
`reliability.invalid_output: deliver` policy: an invalid call arrives with
HTTP 200 and `X-Baton-Invalid-Output: delivered`, and the agent answers it
with an error instead of executing it.

```bash
pip install -r examples/python/requirements.txt
BATON_TOKEN=dev-token python examples/agent-tool-calling/agent.py
BATON_TOKEN=dev-token python examples/agent-tool-calling/agent.py bad-args
```

Expected output with the quick-start mock:

```
turn 0: model called get_weather({"city": "example", "days": 7})
answer: The tool returned: {"city": "example", "days": 7, "forecast": "sunny"}

turn 0: model called get_weather({"city": "example", "days": "7"})
turn 0: Baton flagged it (schema_invalid); returning an error to the model
answer: The tool returned: {"error": "invalid arguments (schema_invalid); check the schema"}
```

With `invalid_output: reject` (see `../configurations/reject-invalid-output.yaml`)
the second run fails with HTTP 422 instead; the SDK raises
`UnprocessableEntityError`.
