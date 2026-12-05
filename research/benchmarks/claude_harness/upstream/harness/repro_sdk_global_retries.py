"""Repro: does a failed synchronous litellm.completion() clear the process-wide
litellm.num_retries setting (utils.py: `litellm.num_retries = None  # ... prevent infinite loops`)?

Measures upstream attempts at the mock for two identical failing calls made after
setting litellm.num_retries = 2 once. If the global is cleared by the first failure,
the second call makes fewer attempts. Also probes whether the openai client's own
max_retries stacks on top (hosted_vllm goes through the OpenAI-compatible path).
"""
import json, urllib.request
import litellm

MOCK = "http://127.0.0.1:9000"


def reset():
    urllib.request.urlopen(urllib.request.Request(MOCK + "/reset", method="POST")).read()


def attempts():
    return sum(json.loads(urllib.request.urlopen(MOCK + "/stats").read())["attempts"].values())


def call():
    try:
        litellm.completion(model="hosted_vllm/mock", api_base=MOCK + "/m/e503/v1", api_key="x",
                           messages=[{"role": "user", "content": "hi"}])
    except Exception as e:  # noqa: BLE001
        return type(e).__name__
    return "ok"


out = {}
litellm.num_retries = 2
for i in (1, 2, 3):
    reset()
    before = litellm.num_retries
    err = call()
    out[f"call_{i}"] = {"litellm.num_retries_before": before, "litellm.num_retries_after": litellm.num_retries,
                        "upstream_attempts": attempts(), "error": err}

# async path, router-less, explicit per-call num_retries (no global)
import asyncio
async def acall(n):
    reset()
    try:
        await litellm.acompletion(model="hosted_vllm/mock", api_base=MOCK + "/m/e503/v1", api_key="x",
                                  messages=[{"role": "user", "content": "hi"}], num_retries=n)
    except Exception as e:  # noqa: BLE001
        return {"num_retries": n, "upstream_attempts": attempts(), "error": type(e).__name__}
for n in (0, 2):
    out[f"async_num_retries_{n}"] = asyncio.run(acall(n))
print(json.dumps(out, indent=1))
