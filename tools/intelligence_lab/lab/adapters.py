"""Model adapters for the comparison arms.

A Direct, B LiteLLM, C Baton transparent, D Direct+intervention, E Baton+intervention.
All arms use the same OpenAI-compatible client with max_retries=0 (no hidden retries),
temperature 0, a fixed seed and identical max_tokens; only base_url and the intervention
list differ. Arms D/E apply interventions client-side in the lab (D) or via Baton (E,
when the intervention exists in Baton; otherwise E is not run for that intervention).

MockAdapter is a scripted policy for harness self-tests. It is NOT a model and its
results are never intelligence evidence (records carry evidence_class=harness_selftest).
"""
import json
import os
import time
import uuid


class MockAdapter:
    base_url = "mock://"

    def __init__(self, policy):
        self.policy = policy  # f(request) -> assistant message dict

    def complete(self, req, timeout):
        msg = self.policy(req)
        pt = sum(len(json.dumps(m)) for m in req["messages"]) // 4 + sum(len(json.dumps(t)) for t in req.get("tools") or []) // 4
        ct = len(json.dumps(msg)) // 4
        return {"choices": [{"message": msg, "finish_reason": "tool_calls" if msg.get("tool_calls") else "stop"}],
                "usage": {"prompt_tokens": pt, "completion_tokens": ct, "total_tokens": pt + ct}}, {"headers": {}, "status": 200}


class OpenAICompatAdapter:
    def __init__(self, base_url, api_key="EMPTY"):
        from openai import OpenAI  # imported lazily: self-tests need no network client
        self.base_url = base_url
        self.client = OpenAI(base_url=base_url, api_key=api_key, max_retries=0)

    def complete(self, req, timeout):
        raw = self.client.chat.completions.with_raw_response.create(timeout=timeout, **req)
        resp = raw.parse().model_dump()
        hdrs = {k: v for k, v in raw.headers.items() if k.lower().startswith("x-baton-")}
        return resp, {"headers": hdrs, "status": raw.status_code}


def make(arm_cfg, policy=None):
    if arm_cfg["base_url"] == "mock://":
        return MockAdapter(policy)
    return OpenAICompatAdapter(arm_cfg["base_url"], arm_cfg.get("api_key") or os.environ.get(arm_cfg.get("api_key_env", ""), "EMPTY"))


def new_call_id():
    return "call_" + uuid.uuid4().hex[:16]


def now():
    return time.time()
