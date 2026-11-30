"""Self-checks for the BatonBench harness (no Baton process required)."""

from __future__ import annotations

import json
import sys

from . import httpclient, tasks, verifiers
from .mock_backend import MockBackend


class FakeCondition:
    name = "fake"
    extra = {"recovery": True}


def _task(suite, scenario, stream, expect):
    return tasks.Task("t", suite, scenario, stream=stream, expect=expect)


def run():
    mock = MockBackend().start()
    try:
        cond = FakeCondition()
        url = mock.url + "/v1/chat/completions"

        body = {"model": "m", "messages": [{"role": "user", "content": "batonbench://text_basic"}], "stream": True,
                "stream_options": {"include_usage": True}}
        res = httpclient.post_stream(url, body, {}, timeout=10)
        v = verifiers.verify(_task("protocol", "text_basic", True, {"kind": "text", "content": "Hello from BatonBench."}), res, cond)
        assert v.passed, v.reason
        canon = verifiers.canonical(res)
        assert canon["usage"], "usage not forwarded"
        assert canon["done"], "stream did not terminate"

        body["messages"][0]["content"] = "batonbench://tool_single"
        body["tools"] = [__import__("benchmarks.batonbench.mock_backend", fromlist=["TOOLS"]).TOOLS["write_file"]]
        res = httpclient.post_stream(url, body, {}, timeout=10)
        v = verifiers.verify(_task("protocol", "tool_single", True, {
            "kind": "tools", "tools": [{"name": "write_file", "args": {"path": "notes.txt", "content": "hello"}}]}), res, cond)
        assert v.passed, v.reason

        body["messages"][0]["content"] = "batonbench://tool_malformed_recoverable"
        first = httpclient.post_stream(url, body, {}, timeout=10)
        first_v = verifiers.verify(_task("recovery", "tool_malformed_recoverable", True, {
            "kind": "tool_recovered", "tools": [{"name": "write_file", "args": {"path": "notes.txt", "content": "hello"}}]}), first, cond)
        assert not first_v.passed, "first attempt should not validate"
        res = httpclient.post_stream(url, body, {}, timeout=10)
        v = verifiers.verify(_task("recovery", "tool_malformed_recoverable", True, {
            "kind": "tool_recovered", "tools": [{"name": "write_file", "args": {"path": "notes.txt", "content": "hello"}}]}), res, cond)
        assert v.passed, v.reason
        assert v.kind == "tools", "recovery did not produce a valid second attempt"

        body["messages"][0]["content"] = "batonbench://text_negative"
        res = httpclient.post_stream(url, body, {}, timeout=10)
        v = verifiers.verify(_task("recovery", "text_negative", True, {"kind": "text", "content": "UNCHANGED: 42"}), res, cond)
        assert v.passed, v.reason

        # A wrong expectation must fail, proving the verifier is independent.
        bad = verifiers.verify(_task("protocol", "text_basic", True, {"kind": "text", "content": "WRONG"}), res, cond)
        assert not bad.passed, "verifier accepted wrong content"

        print("batonbench selftest: PASS")
        print(json.dumps({"attempts": mock.state.attempts}, indent=2))
        return 0
    finally:
        mock.stop()


if __name__ == "__main__":
    sys.exit(run())
