# Agent frameworks

Any framework that can use an OpenAI-compatible endpoint with a custom base
URL can use Baton. What has actually been run:

| Framework | Status | Notes |
|---|---|---|
| Custom Python agent loop | tested for this release | [examples/agent-tool-calling](../../examples/agent-tool-calling/) — handles `X-Baton-Invalid-Output` |
| Qualification agent harness | live-tested (GPU) | the 30-task harness in `tools/ascension/harness` drove 60 runs per arm through Baton |
| OpenCode | one live task, CPU model (OpenCode 1.19.0, Qwen2.5-0.5B on llama.cpp) | [examples/opencode](../../examples/opencode/) |
| LangChain (`ChatOpenAI`), LlamaIndex (`OpenAILike`), OpenAI Agents SDK, Vercel AI SDK (`@ai-sdk/openai-compatible`) | not tested | expected to work through their OpenAI-compatible clients |
| Claude Code (via `/v1/messages`), Codex (via `/v1/responses`) | not tested | the endpoints are fixture-tested subsets; real clients were never run |

## Configuration pattern

Set the framework's OpenAI base URL to `http://<baton>:8080/v1`, its API key
to a Baton token, and its model to a name Baton serves (the profile id, the
served name, `default`, or an alias you configure). If a framework insists on
a specific model name, add it to `model.aliases`.

LangChain example (not tested):

```python
from langchain_openai import ChatOpenAI
llm = ChatOpenAI(base_url="http://127.0.0.1:8080/v1", api_key=os.environ["BATON_TOKEN"],
                 model="qwen2.5-7b-instruct-awq")
```

## Things frameworks handle differently

- **Invalid tool calls.** With the default `deliver` policy, a framework sees
  exactly what vLLM would have returned; most frameworks then fail to parse the
  arguments or the tool raises, and the error goes back to the model. With
  `reject`, the framework receives HTTP 422; check whether it retries or
  surfaces that.
- **Retries.** Many frameworks retry 429/5xx automatically. Baton's 429 and
  503 carry `Retry-After`.
- **Session headers.** For session budgets and repeat detection, send
  `X-Baton-Session-Id`, or set `sessions.agent_headers: true` to use the
  session headers some agents already send.
- **Unknown request fields.** Baton rejects unknown top-level fields. If a
  framework sends a vendor field, list it in `security.allowed_unknown_fields`
  (accepted and dropped).

Reports of frameworks working or failing behind Baton are welcome as issues.
