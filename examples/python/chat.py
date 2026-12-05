"""Send a normal and a streaming request through Baton with the OpenAI SDK.

    pip install -r requirements.txt
    BATON_URL=http://127.0.0.1:8080/v1 BATON_TOKEN=dev-token python chat.py
"""
import os

from openai import OpenAI

client = OpenAI(
    base_url=os.environ.get("BATON_URL", "http://127.0.0.1:8080/v1"),
    api_key=os.environ["BATON_TOKEN"],  # Baton's client token, not an upstream key
)
model = os.environ.get("BATON_MODEL", "qwen2.5-0.5b-instruct")

reply = client.chat.completions.create(
    model=model,
    messages=[{"role": "user", "content": "Say hello in five words."}],
)
print("non-streaming:", reply.choices[0].message.content)

print("streaming:    ", end="", flush=True)
stream = client.chat.completions.create(
    model=model,
    messages=[{"role": "user", "content": "Say hello in five words."}],
    stream=True,
)
for chunk in stream:
    if chunk.choices and chunk.choices[0].delta.content:
        print(chunk.choices[0].delta.content, end="", flush=True)
print()
