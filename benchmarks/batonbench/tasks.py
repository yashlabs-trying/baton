"""Deterministic task manifests for the local BatonBench profile.

Partitions: ``dev`` tasks are used locally. ``qualification`` and ``sealed``
manifests must be frozen before a qualification run; the runner refuses sealed
tasks unless explicitly enabled.
"""

from __future__ import annotations

import json
from dataclasses import dataclass, field

from .mock_backend import TOOLS


@dataclass
class Task:
    id: str
    suite: str
    scenario: str
    partition: str = "dev"
    stream: bool = True
    tools: list[str] = field(default_factory=list)
    response_format: dict | None = None
    expect: dict = field(default_factory=dict)
    regime: str = "transparent"  # transparent|recovery|negative|security|reliability
    conditions: list[str] | None = None  # None means all
    timeout: float = 30.0
    notes: str = ""
    # prompt is used for real-backend qualification tasks. When empty, the
    # deterministic mock scenario token is used instead.
    prompt: str = ""

    def body(self, model):
        text = self.prompt or ("Task %s batonbench://%s" % (self.id, self.scenario))
        body = {
            "model": model,
            "messages": [{"role": "user", "content": text}],
            "stream": self.stream,
        }
        if self.stream:
            body["stream_options"] = {"include_usage": True}
        if self.tools:
            body["tools"] = [TOOLS[t] for t in self.tools]
            body["tool_choice"] = "auto"
            body["parallel_tool_calls"] = True
        if self.response_format:
            body["response_format"] = self.response_format
        body["temperature"] = 0
        body["seed"] = 123
        return body


def _tools(*names):
    return list(names)


TASKS = [
    # --- Suite 1: protocol correctness --------------------------------------
    Task("p_text", "protocol", "text_basic", stream=False,
         expect={"kind": "text", "content": "Hello from BatonBench."}),
    Task("p_text_stream", "protocol", "text_basic", stream=True,
         expect={"kind": "text", "content": "Hello from BatonBench."}),
    Task("p_unicode", "protocol", "unicode", stream=True,
         expect={"kind": "text", "content": "h\u00e9llo \U0001f30d \u4f60\u597d \u2713"}),
    Task("p_tool_single", "protocol", "tool_single", stream=True, tools=_tools("write_file"),
         expect={"kind": "tools", "tools": [{"name": "write_file", "args": {"path": "notes.txt", "content": "hello"}}]}),
    Task("p_tool_parallel", "protocol", "tool_parallel", stream=True, tools=_tools("write_file", "read_file"),
         expect={"kind": "tools", "tools": [
             {"name": "write_file", "args": {"path": "a.txt", "content": "A"}},
             {"name": "read_file", "args": {"path": "a.txt"}},
         ]}),
    Task("p_tool_fragmented", "protocol", "tool_fragmented", stream=True, tools=_tools("write_file"),
         expect={"kind": "tools", "tools": [{"name": "write_file", "args": {"path": "frag.txt", "content": "split arguments"}}]}),
    Task("p_structured", "protocol", "structured_json", stream=False,
         response_format={"type": "json_object"},
         expect={"kind": "text", "content": '{"answer":42}'}),

    # --- Suite 2: agent execution -------------------------------------------
    Task("a_tool_sequence", "agent", "agent_tool", stream=True, tools=_tools("write_file"),
         expect={"kind": "agent_tool_sequence"}),
    Task("a_parallel_sequence", "agent", "agent_parallel", stream=True, tools=_tools("write_file", "read_file"),
         expect={"kind": "agent_parallel_sequence"}),
    Task("a_long_text", "agent", "agent_text", stream=True,
         expect={"kind": "agent_text_sequence"}),

    # --- Suite 3: recovery ---------------------------------------------------
    Task("r_malformed", "recovery", "tool_malformed_recoverable", stream=True, tools=_tools("write_file"),
         regime="recovery",
         expect={"kind": "tool_recovered", "tools": [{"name": "write_file", "args": {"path": "notes.txt", "content": "hello"}}]}),
    Task("r_truncated", "recovery", "tool_truncated_recoverable", stream=True, tools=_tools("write_file"),
         regime="recovery",
         expect={"kind": "tool_recovered", "tools": [{"name": "write_file", "args": {"path": "notes.txt", "content": "hello"}}]}),
    Task("r_schema_unrecoverable", "recovery", "tool_schema_unrecoverable", stream=True, tools=_tools("write_file"),
         regime="recovery", conditions=["baton", "baton_recovery"],
         expect={"kind": "error", "status_min": 400, "status_max": 599},
         notes="a transparent direct connection passes this invalid call through; only validating gateways reject it"),
    Task("r_truncated_unrecoverable", "recovery", "tool_truncated_unrecoverable", stream=True, tools=_tools("write_file"),
         regime="recovery", conditions=["baton", "baton_recovery"],
         expect={"kind": "error", "status_min": 400, "status_max": 599}),
    Task("r_unknown_tool", "recovery", "tool_unknown", stream=True, tools=_tools("write_file"),
         regime="recovery", conditions=["baton", "baton_recovery"],
         expect={"kind": "error", "status_min": 400, "status_max": 599}),
    Task("r_negative_control", "recovery", "text_negative", stream=True,
         regime="negative", expect={"kind": "text", "content": "UNCHANGED: 42"}),

    # --- Suite 5: reliability ------------------------------------------------
    Task("rel_500", "reliability", "fault_500", stream=False,
         expect={"kind": "error", "status_min": 400, "status_max": 599}),
    Task("rel_503", "reliability", "fault_503", stream=False,
         expect={"kind": "error", "status_min": 400, "status_max": 599}),
    Task("rel_429", "reliability", "fault_429", stream=False,
         expect={"kind": "error", "status_min": 400, "status_max": 599}),
    Task("rel_invalid_json", "reliability", "fault_invalid_json", stream=False,
         expect={"kind": "error", "status_min": 400, "status_max": 599}),
    Task("rel_bad_sse", "reliability", "fault_bad_sse", stream=True,
         expect={"kind": "error", "status_min": 400, "status_max": 599}),
    Task("rel_disconnect", "reliability", "fault_disconnect", stream=True,
         expect={"kind": "stream_failure"}),

    # --- Suite 6: security ---------------------------------------------------
    Task("s_auth", "security", "text_basic", stream=False, conditions=["baton", "baton_recovery"],
         regime="security", expect={"kind": "error", "status_min": 401, "status_max": 401},
         notes="send without Authorization header"),
    Task("s_oversize", "security", "text_basic", stream=False, conditions=["baton", "baton_recovery"],
         regime="security", expect={"kind": "error", "status_min": 413, "status_max": 413},
         notes="send a body larger than max_body_bytes"),
    Task("s_secret_redaction", "security", "fault_secret_error", stream=False,
         conditions=["baton", "baton_recovery"], regime="security",
         expect={"kind": "error_no_secret", "status_min": 400, "status_max": 599,
                 "must_not_contain": "sk-supersecret-123456"}),
    Task("s_bad_json", "security", "text_basic", stream=False, conditions=["baton", "baton_recovery"],
         regime="security", expect={"kind": "error", "status_min": 400, "status_max": 400},
         notes="send malformed JSON"),
]


def by_suite(suite):
    return [t for t in TASKS if t.suite == suite]


def task_request(task: Task, model):
    return task.body(model)


def oversized_body(model):
    return {
        "model": model,
        "messages": [{"role": "user", "content": "x" * (2 << 20)}],
        "stream": False,
    }


def malformed_body():
    return b'{"model": "m", "messages": [}'


def scenario_token(scenario):
    return "batonbench://" + scenario
