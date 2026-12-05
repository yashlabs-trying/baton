# Clients: OpenAI SDKs, Go and curl

Baton is an OpenAI-compatible endpoint. Any client that lets you set a base
URL works with two changes: the base URL becomes `http://<baton-host>:8080/v1`
and the API key becomes a Baton token (`auth.tokens`). The upstream's own key
never goes to clients.

| Client | Status | Example |
|---|---|---|
| OpenAI Python SDK | tested with `openai` 3.63.0 against the quick-start mock | [examples/python](../../examples/python/) |
| OpenAI JS/TS SDK | tested with `openai` 7.71.0 on Node 22 against the quick-start mock | [examples/javascript](../../examples/javascript/) |
| Go `net/http` (standard library) | tested against the quick-start mock | [examples/go](../../examples/go/) |
| curl | tested against the quick-start mock | [examples/curl](../../examples/curl/) |
| Agent tool loop (Python) | tested, valid and invalid-call modes | [examples/agent-tool-calling](../../examples/agent-tool-calling/) |

"Tested" means the example was run end to end through Baton `0.3.0-rc.1` for
this release. The examples use only the core chat-completions call, which
older 1.x Python and 4.x JS SDKs also provide.

## Python

```python
import os
from openai import OpenAI

client = OpenAI(base_url="http://127.0.0.1:8080/v1", api_key=os.environ["BATON_TOKEN"])

resp = client.chat.completions.create(
    model="qwen2.5-0.5b-instruct",
    messages=[{"role": "user", "content": "Say hello in five words."}],
)
print(resp.choices[0].message.content)

stream = client.chat.completions.create(
    model="qwen2.5-0.5b-instruct",
    messages=[{"role": "user", "content": "Say hello in five words."}],
    stream=True,
)
for chunk in stream:
    if chunk.choices and chunk.choices[0].delta.content:
        print(chunk.choices[0].delta.content, end="")
```

## JavaScript / TypeScript

```js
import OpenAI from "openai";

const client = new OpenAI({ baseURL: "http://127.0.0.1:8080/v1", apiKey: process.env.BATON_TOKEN });
const resp = await client.chat.completions.create({
  model: "qwen2.5-0.5b-instruct",
  messages: [{ role: "user", content: "Say hello in five words." }],
});
console.log(resp.choices[0].message.content);
```

## Go

The [Go example](../../examples/go/main.go) uses only `net/http` and
`encoding/json`; any Go OpenAI client that accepts a custom base URL works the
same way.

## Reading Baton's signals in a client

Baton's extra information is in response headers, so standard SDK calls keep
working. To read them:

- Python: `client.chat.completions.with_raw_response.create(...)` returns an
  object with `.headers` and `.parse()`
  ([agent example](../../examples/agent-tool-calling/agent.py)).
- JavaScript: `client.chat.completions.create(...).withResponse()` returns
  `{ data, response }`.

What to check in an agent loop:

| Header or status | Meaning | Suggested client behaviour |
|---|---|---|
| `X-Baton-Invalid-Output: delivered` | the model's tool call failed validation (`X-Baton-Error-Code`) | do not execute it; send the model a tool error and let it retry |
| HTTP 422 (`invalid_output: reject`) | same, as an error; the Python SDK raises `UnprocessableEntityError` | same |
| HTTP 429 | this credential is over its rate or concurrency share | back off for `Retry-After` |
| HTTP 503 | the gateway is full | back off for `Retry-After` |
| HTTP 502 with `X-Baton-Dispatch: not_dispatched` | upstream unreachable before dispatch | safe to retry |
| HTTP 502/504 otherwise | the model may have run | retry only if the turn is idempotent for you |

The OpenAI SDKs retry 429 and 5xx responses automatically by default (two
retries); keep that in mind when you size limits.
