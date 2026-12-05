"""A minimal tool-calling agent loop through Baton (OpenAI SDK).

The loop sends a request with one tool, executes the call locally, returns the
result and prints the final answer. It also shows how to read Baton's
invalid-output diagnostics: with the default `reliability.invalid_output:
deliver`, a call that fails schema validation is still returned (HTTP 200)
with `X-Baton-Invalid-Output: delivered`, so the agent can correct itself.

    pip install -r ../python/requirements.txt
    BATON_TOKEN=dev-token python agent.py                 # valid call
    BATON_TOKEN=dev-token python agent.py "bad-args"      # mock sends an invalid call
"""
import json
import os
import sys

from openai import OpenAI

client = OpenAI(base_url=os.environ.get("BATON_URL", "http://127.0.0.1:8080/v1"), api_key=os.environ["BATON_TOKEN"])
model = os.environ.get("BATON_MODEL", "qwen2.5-0.5b-instruct")

tools = [{
    "type": "function",
    "function": {
        "name": "get_weather",
        "description": "Current weather for a city.",
        "parameters": {
            "type": "object",
            "properties": {"city": {"type": "string"}, "days": {"type": "integer", "minimum": 1}},
            "required": ["city", "days"],
            "additionalProperties": False,
        },
    },
}]


def get_weather(city, days):
    return {"city": city, "days": days, "forecast": "sunny"}


messages = [{"role": "user", "content": " ".join(sys.argv[1:]) or "What is the weather in Paris for 2 days?"}]
for turn in range(4):
    raw = client.chat.completions.with_raw_response.create(model=model, messages=messages, tools=tools)
    resp = raw.parse()
    status = raw.headers.get("x-baton-invalid-output")
    msg = resp.choices[0].message
    if not msg.tool_calls:
        print("answer:", msg.content)
        break
    messages.append({"role": "assistant", "content": msg.content, "tool_calls": [c.model_dump() for c in msg.tool_calls]})
    for call in msg.tool_calls:
        print(f"turn {turn}: model called {call.function.name}({call.function.arguments})")
        if status == "delivered":
            # Baton flagged the call as invalid (header X-Baton-Error-Code says why).
            # Never execute it blindly: tell the model what was wrong.
            result = {"error": f"invalid arguments ({raw.headers.get('x-baton-error-code')}); check the schema"}
            print(f"turn {turn}: Baton flagged it ({raw.headers.get('x-baton-error-code')}); returning an error to the model")
        else:
            args = json.loads(call.function.arguments)
            result = get_weather(**args)
        messages.append({"role": "tool", "tool_call_id": call.id, "content": json.dumps(result)})
