"""Deterministic unit tests for the lab (no model, no network).
run: python3 -I tools/intelligence_lab/tests/test_lab.py"""
import json
import os
import sys
import unittest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
from lab import analysis, interventions as iv  # noqa: E402
import qwen_tokens as q  # noqa: E402


def wf(content, path="a.json"):
    return {"role": "assistant", "content": None, "tool_calls": [{"id": "c", "type": "function", "function": {"name": "write_file", "arguments": json.dumps({"path": path, "content": content})}}]}


class T(unittest.TestCase):
    def ctx(self):
        return {"task": {}, "episode": {}, "edits": []}

    def test_literal_rewrite(self):
        m = iv.PythonLiteralJSON().transform_response(wf("{'k': 'v', 'n': [1, True, None]}"), self.ctx())
        self.assertEqual(json.loads(json.loads(m["tool_calls"][0]["function"]["arguments"])["content"]), {"k": "v", "n": [1, True, None]})

    def test_literal_abstains_on_lossy_and_non_json_paths(self):
        for content, path in (("{'k': (1, 2)}", "a.json"), ("{1: 'x'}", "a.json"), ("{'k': 'v'}", "a.txt"), ('{"k": "v"}', "a.json"), ("print(1)", "a.json")):
            msg = wf(content, path)
            before = json.dumps(msg)
            out = iv.PythonLiteralJSON().transform_response(msg, self.ctx())
            self.assertEqual(json.dumps(out), before, (content, path))

    def test_transforms_do_not_mutate_client_request(self):
        req = {"messages": [{"role": "user", "content": "x"}], "tools": [{"type": "function", "function": {"name": "f", "parameters": {"type": "object", "title": "T", "properties": {"a": {"type": "string", "examples": ["e"]}}, "additionalProperties": False}}}]}
        snap = json.dumps(req)
        for cls in (iv.StripRootAPFalse, iv.CompactSchemas, iv.RequiredFirst, iv.StableToolOrder, iv.JSONReminder, iv.TypedJSONTool):
            cls().transform_request(req, self.ctx())
        self.assertEqual(json.dumps(req), snap)

    def test_prune_is_sticky_and_keeps_called(self):
        tools = [{"type": "function", "function": {"name": n, "description": d, "parameters": {"type": "object", "properties": {}}}}
                 for n, d in (("read_file", ""), ("write_file", ""), ("lookup_record", "look up a record by key"), ("send_email", "send mail"), ("get_weather", "weather"))]
        p = iv.LexicalPrune(k=1, core=["read_file", "write_file"])
        c = self.ctx()
        r1 = p.transform_request({"messages": [{"role": "user", "content": "lookup record K1"}], "tools": tools}, c)
        self.assertEqual(sorted(t["function"]["name"] for t in r1["tools"]), ["lookup_record", "read_file", "write_file"])
        r2 = p.transform_request({"messages": [{"role": "user", "content": "lookup record K1"}, {"role": "user", "content": "weather"}], "tools": tools}, c)
        self.assertEqual([t["function"]["name"] for t in r1["tools"]], [t["function"]["name"] for t in r2["tools"]])

    def test_mcnemar_and_holm(self):
        self.assertAlmostEqual(analysis.mcnemar_exact(0, 0), 1.0)
        self.assertAlmostEqual(analysis.mcnemar_exact(6, 0), 0.03125)
        self.assertEqual(analysis.holm([0.01, 0.04, 0.03]), [0.03, 0.06, 0.06])

    def test_tool_call_tokens_are_single(self):
        self.assertEqual(len(q.ENC.encode("<tool_call>", allowed_special="all")), 1)
        self.assertEqual(len(q.ENC.encode("</tool_call>", allowed_special="all")), 1)


if __name__ == "__main__":
    unittest.main(verbosity=1)
