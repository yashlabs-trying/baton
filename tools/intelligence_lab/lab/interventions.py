"""Intervention registry. Each intervention is a small, pure object with optional hooks:

  transform_request(req, ctx) -> req      model-facing request (tools/messages) before dispatch
  transform_response(msg, ctx) -> msg      model output (tool-call arguments) before execution
  episode_policy(state, ctx) -> action     after a final (no tool call) answer: None or a continuation message
  executor_flags                           flags passed to the common tool executor

Every hook records what it changed in ctx["edits"], so effective_request_differences.jsonl
shows the exact difference between the client's request and what the model saw.
Original contracts are never mutated: transforms deep-copy.
Levels: 1 transparent, 2 authorized, 3 agent-assisted (see hypothesis_registry.json).
"""
import ast
import copy
import json
import math
import re

REGISTRY = {}


def register(cls):
    REGISTRY[cls.name] = cls
    return cls


class Intervention:
    name = "identity"
    hypothesis = None
    level = 1
    extra_inference = False
    executor_flags = {}

    def __init__(self, **params):
        self.params = params

    def transform_request(self, req, ctx):
        return req

    def transform_response(self, msg, ctx):
        return msg

    def episode_policy(self, state, ctx):
        return None


@register
class Identity(Intervention):
    name = "identity"


def _tools(req):
    return req.get("tools") or []


@register
class StripRootAPFalse(Intervention):
    """G3a: model sees root additionalProperties removed; the executor still validates the original."""
    name, hypothesis, level = "strip_root_ap_false", "G3a", 1

    def transform_request(self, req, ctx):
        req = copy.deepcopy(req)
        for t in _tools(req):
            p = t["function"].get("parameters")
            if isinstance(p, dict) and p.get("type") == "object" and p.get("additionalProperties") is False:
                del p["additionalProperties"]
                ctx["edits"].append({"op": "strip_ap", "tool": t["function"]["name"]})
        return req


def _strip_ann(x, ctx, path):
    if isinstance(x, dict):
        out = {}
        for k, v in x.items():
            if k in ("title", "examples"):
                ctx["edits"].append({"op": "drop_annotation", "path": path + "/" + k})
                continue
            out[k] = _strip_ann(v, ctx, path + "/" + k)
        return out
    if isinstance(x, list):
        return [_strip_ann(v, ctx, path + "/%d" % i) for i, v in enumerate(x)]
    return x


@register
class CompactSchemas(Intervention):
    """G4b/O17: drop non-semantic JSON-Schema annotations (title, examples)."""
    name, hypothesis, level = "compact_schemas", "G4b", 2

    def transform_request(self, req, ctx):
        req = copy.deepcopy(req)
        for t in _tools(req):
            t["function"]["parameters"] = _strip_ann(t["function"].get("parameters") or {}, ctx, t["function"]["name"])
        return req


@register
class RequiredFirst(Intervention):
    """G1a: required properties first (order only)."""
    name, hypothesis, level = "required_first", "G1a", 2

    def transform_request(self, req, ctx):
        req = copy.deepcopy(req)
        for t in _tools(req):
            p = t["function"].get("parameters") or {}
            props, req_ = p.get("properties"), p.get("required") or []
            if isinstance(props, dict):
                new = {k: props[k] for k in req_ if k in props}
                new.update({k: v for k, v in props.items() if k not in new})
                if list(new) != list(props):
                    ctx["edits"].append({"op": "reorder_properties", "tool": t["function"]["name"]})
                p["properties"] = new
        return req


@register
class StableToolOrder(Intervention):
    """G2a: canonical (name-sorted) tool order."""
    name, hypothesis, level = "stable_tool_order", "G2a", 2

    def transform_request(self, req, ctx):
        req = copy.deepcopy(req)
        before = [t["function"]["name"] for t in _tools(req)]
        req["tools"] = sorted(_tools(req), key=lambda t: t["function"]["name"])
        if [t["function"]["name"] for t in req["tools"]] != before:
            ctx["edits"].append({"op": "sort_tools"})
        return req


WORD = re.compile(r"[a-z0-9]+")


def _words(s):
    out = []
    for w in WORD.findall(s.lower().replace("_", " ")):
        out.append(w)
    return out


def _tool_text(t):
    f = t["function"]
    return " ".join([f["name"], f.get("description", ""), json.dumps(f.get("parameters", {}))])


@register
class LexicalPrune(Intervention):
    """T4a/T8a: keep `core` tools + top-k BM25 matches to the first user message; subset is computed once
    per episode (sticky, prefix-stable) and tools already called are always kept. With restore=True (T4b)
    a call to a pruned tool triggers exactly one re-issue with the full catalog."""
    name, hypothesis, level = "lexical_prune", "T4a", 2

    def transform_request(self, req, ctx):
        k = self.params.get("k", 8)
        core = set(self.params.get("core", ["read_file", "write_file", "list_files", "run_python"]))
        st = ctx["episode"]
        if st.get("full_catalog_restored"):
            return req
        if "kept" not in st:
            query = next((m["content"] for m in req["messages"] if m["role"] == "user"), "") or ""
            docs = {t["function"]["name"]: _words(_tool_text(t)) for t in _tools(req)}
            st["kept"] = sorted(core & set(docs)) + [n for n, _ in _bm25(_words(query), docs, k) if n not in core]
            st["catalog_names"] = list(docs)
        keep = set(st["kept"]) | set(st.get("called", []))
        req = copy.deepcopy(req)
        before = len(_tools(req))
        req["tools"] = [t for t in _tools(req) if t["function"]["name"] in keep]
        ctx["edits"].append({"op": "prune_tools", "from": before, "to": len(req["tools"])})
        return req

    def transform_response(self, msg, ctx):
        st = ctx["episode"]
        for c in msg.get("tool_calls") or []:
            st.setdefault("called", []).append(c["function"]["name"])
            if self.params.get("restore") and c["function"]["name"] not in st.get("kept", []) \
                    and c["function"]["name"] in st.get("catalog_names", []):
                st["full_catalog_restored"] = True
        return msg


def _bm25(q, docs, k, k1=1.2, b=0.75):
    n = len(docs)
    avg = sum(len(d) for d in docs.values()) / max(n, 1)
    df = {}
    for d in docs.values():
        for w in set(d):
            df[w] = df.get(w, 0) + 1
    scores = []
    for name, d in docs.items():
        s = 0.0
        for w in set(q):
            if w not in df:
                continue
            tf = d.count(w)
            idf = math.log(1 + (n - df[w] + 0.5) / (df[w] + 0.5))
            s += idf * tf * (k1 + 1) / (tf + k1 * (1 - b + b * len(d) / avg))
        scores.append((name, s))
    scores.sort(key=lambda x: (-x[1], x[0]))
    return scores[:k]


@register
class OracleSubset(Intervention):
    """T2: upper bound. Keeps only tools listed in the task's `oracle_tools` (never deployable)."""
    name, hypothesis, level = "oracle_subset", "T2", 2

    def transform_request(self, req, ctx):
        names = set(ctx["task"].get("oracle_tools") or [])
        if not names:
            return req
        req = copy.deepcopy(req)
        before = len(_tools(req))
        req["tools"] = [t for t in _tools(req) if t["function"]["name"] in names]
        ctx["edits"].append({"op": "oracle_subset", "from": before, "to": len(req["tools"])})
        return req


LOSSLESS = (dict, list, str, int, float, bool, type(None))


def _lossless(v):
    if isinstance(v, dict):
        return all(isinstance(k, str) for k in v) and all(_lossless(x) for x in v.values())
    if isinstance(v, list):
        return all(_lossless(x) for x in v)
    return isinstance(v, LOSSLESS) and not (isinstance(v, float) and not math.isfinite(v))


@register
class PythonLiteralJSON(Intervention):
    """M14a: for write_file to *.json whose content is not JSON but is a lossless Python literal,
    rewrite content as JSON. Abstains on tuples/sets/bytes/non-str keys/NaN or anything ambiguous."""
    name, hypothesis, level = "python_literal_json", "M14a", 2

    def transform_response(self, msg, ctx):
        for c in msg.get("tool_calls") or []:
            if c["function"]["name"] != "write_file":
                continue
            try:
                args = json.loads(c["function"]["arguments"])
            except ValueError:
                continue
            path, content = args.get("path", ""), args.get("content")
            if not str(path).endswith(".json") or not isinstance(content, str):
                continue
            try:
                json.loads(content)
                continue  # already JSON
            except ValueError:
                pass
            try:
                v = ast.literal_eval(content)
            except (ValueError, SyntaxError, MemoryError, RecursionError):
                ctx["edits"].append({"op": "literal_json_abstain", "reason": "not a literal"})
                continue
            if not isinstance(v, (dict, list)) or not _lossless(v):
                ctx["edits"].append({"op": "literal_json_abstain", "reason": "lossy literal"})
                continue
            args["content"] = json.dumps(v, ensure_ascii=False)
            c["function"]["arguments"] = json.dumps(args, ensure_ascii=False)
            ctx["edits"].append({"op": "literal_json_rewrite", "path": path})
        return msg


@register
class JSONReminder(Intervention):
    """M14b: append one sentence to write_file's description."""
    name, hypothesis, level = "json_reminder", "M14b", 2
    TEXT = " For .json paths, content must be valid JSON (double quotes)."

    def transform_request(self, req, ctx):
        req = copy.deepcopy(req)
        for t in _tools(req):
            if t["function"]["name"] == "write_file":
                t["function"]["description"] = t["function"].get("description", "") + self.TEXT
                ctx["edits"].append({"op": "append_description", "tool": "write_file"})
        return req


WRITE_JSON = {"type": "function", "function": {
    "name": "write_json", "description": "Write a JSON value to a file. Pass the value itself; the tool serializes it.",
    "parameters": {"type": "object", "properties": {"path": {"type": "string"}, "value": {}}, "required": ["path", "value"]}}}


@register
class TypedJSONTool(Intervention):
    """G6b: add write_json (agent-assisted: the common executor implements it)."""
    name, hypothesis, level = "typed_json_tool", "G6b", 3
    executor_flags = {"write_json": True}

    def transform_request(self, req, ctx):
        req = copy.deepcopy(req)
        if not any(t["function"]["name"] == "write_json" for t in _tools(req)):
            req["tools"] = _tools(req) + [copy.deepcopy(WRITE_JSON)]
            ctx["edits"].append({"op": "add_tool", "tool": "write_json"})
        return req


@register
class ActionableErrors(Intervention):
    """C4a/O08: executor adds the next valid action to errors (file list on not-found; print hint on silent output)."""
    name, hypothesis, level = "actionable_errors", "C4a", 3
    executor_flags = {"actionable_errors": True}


@register
class CompletionContract(Intervention):
    """E1a: if the model gives a final answer while a declared artifact is missing and turns remain,
    issue exactly one corrective continuation."""
    name, hypothesis, level, extra_inference = "completion_contract", "E1a", 3, True

    def episode_policy(self, state, ctx):
        if state.get("contract_used"):
            return None
        missing = [p for p in ctx["task"].get("required_artifacts", []) if not state["exists"](p)]
        if missing and state["turns_left"] > 0:
            state["contract_used"] = True
            ctx["edits"].append({"op": "completion_continuation", "missing": missing})
            return {"role": "user", "content": "The task is not complete: required file(s) %s do not exist yet. "
                                               "Create them now using the tools." % ", ".join(missing)}
        return None


@register
class ObservationMask(Intervention):
    """C1a: replace tool outputs older than the last `keep` with a placeholder (authorized history rewrite)."""
    name, hypothesis, level = "observation_mask", "C1a", 2

    def transform_request(self, req, ctx):
        keep = self.params.get("keep", 2)
        idx = [i for i, m in enumerate(req["messages"]) if m["role"] == "tool"]
        old = idx[:-keep] if keep else idx
        if not old:
            return req
        req = copy.deepcopy(req)
        for i in old:
            req["messages"][i]["content"] = "[earlier tool output omitted]"
        ctx["edits"].append({"op": "mask_observations", "count": len(old)})
        return req


@register
class JSONReminderMinimal(Intervention):
    """G2: minimal representation reminder."""
    name, hypothesis, level = "json_reminder_minimal", "G2", 2
    TEXT = " For .json files, write valid JSON."

    def transform_request(self, req, ctx):
        req = copy.deepcopy(req)
        for t in _tools(req):
            if t["function"]["name"] == "write_file":
                t["function"]["description"] = t["function"].get("description", "") + self.TEXT
                ctx["edits"].append({"op": "append_description_minimal", "tool": "write_file"})
        return req


@register
class JSONReminderPrecise(Intervention):
    """G6: explicitly distinguish JSON from Python dict expression syntax."""
    name, hypothesis, level = "json_reminder_precise", "G6", 2
    TEXT = " For .json paths, content must be JSON with double-quoted keys and strings; do not use Python dict syntax."

    def transform_request(self, req, ctx):
        req = copy.deepcopy(req)
        for t in _tools(req):
            if t["function"]["name"] == "write_file":
                t["function"]["description"] = t["function"].get("description", "") + self.TEXT
                ctx["edits"].append({"op": "append_description_precise", "tool": "write_file"})
        return req


@register
class JSONReminderParameter(Intervention):
    """G4: put the reminder in the content parameter description, not the tool description."""
    name, hypothesis, level = "json_reminder_parameter", "G4", 2
    TEXT = " For .json paths this string must be valid JSON (double quotes, not Python dict syntax)."

    def transform_request(self, req, ctx):
        req = copy.deepcopy(req)
        for t in _tools(req):
            if t["function"]["name"] != "write_file":
                continue
            p = t["function"].get("parameters") or {}
            props = p.get("properties") or {}
            if "content" in props and isinstance(props["content"], dict):
                props["content"]["description"] = props["content"].get("description", "") + self.TEXT
                ctx["edits"].append({"op": "append_content_parameter", "tool": "write_file"})
        return req


@register
class FieldWeightedPrune(Intervention):
    """T3/T14: BM25 with tool-name and description field weighting, sticky per episode, restore on miss."""
    name, hypothesis, level = "field_weighted_prune", "T3", 2

    def transform_request(self, req, ctx):
        st = ctx["episode"]
        k = self.params.get("k", 8)
        if st.get("full_catalog_restored"):
            return req
        core = set(self.params.get("core", ["read_file", "write_file", "list_files", "run_python"]))
        tools = _tools(req)
        if "kept" not in st:
            query = next((m["content"] for m in req["messages"] if m["role"] == "user"), "") or ""
            docs = {}
            for t in tools:
                f = t["function"]
                name = f["name"]
                desc = f.get("description", "")
                docs[name] = _words(name) * 3 + _words(desc) + _words(json.dumps(f.get("parameters", {})))
            st["kept"] = sorted(core & set(docs)) + [n for n, _ in _bm25(_words(query), docs, k) if n not in core]
            st["catalog_names"] = list(docs)
        keep = set(st["kept"]) | set(st.get("called", []))
        req = copy.deepcopy(req)
        before = len(_tools(req))
        req["tools"] = [t for t in _tools(req) if t["function"]["name"] in keep]
        ctx["edits"].append({"op": "field_weighted_prune", "from": before, "to": len(req["tools"]), "k": k})
        return req

    def transform_response(self, msg, ctx):
        st = ctx["episode"]
        for c in msg.get("tool_calls") or []:
            st.setdefault("called", []).append(c["function"]["name"])
            if self.params.get("restore", True) and c["function"]["name"] not in st.get("kept", []) \
                    and c["function"]["name"] in st.get("catalog_names", []):
                st["full_catalog_restored"] = True
        return msg


@register
class TokenBudgetPrune(Intervention):
    """T15: greedy BM25 shortlist under an approximate token budget, with sticky restore."""
    name, hypothesis, level = "token_budget_prune", "T15", 2

    def transform_request(self, req, ctx):
        st = ctx["episode"]
        budget = self.params.get("budget_tokens", 6000)
        if st.get("full_catalog_restored"):
            return req
        core = set(self.params.get("core", ["read_file", "write_file", "list_files", "run_python"]))
        tools = _tools(req)
        if "kept" not in st:
            query = next((m["content"] for m in req["messages"] if m["role"] == "user"), "") or ""
            docs = {t["function"]["name"]: _words(_tool_text(t)) for t in tools}
            ranked = [n for n, _ in _bm25(_words(query), docs, len(docs))]
            keep = [n for n in core if n in docs]
            used = sum(len(json.dumps(t)) // 4 for t in tools if t["function"]["name"] in keep)
            for n in ranked:
                if n in keep:
                    continue
                cost = len(json.dumps(next(t for t in tools if t["function"]["name"] == n))) // 4
                if used + cost <= budget:
                    keep.append(n)
                    used += cost
            st["kept"] = keep
            st["catalog_names"] = list(docs)
        keep = set(st["kept"]) | set(st.get("called", []))
        req = copy.deepcopy(req)
        before = len(_tools(req))
        req["tools"] = [t for t in _tools(req) if t["function"]["name"] in keep]
        ctx["edits"].append({"op": "token_budget_prune", "from": before, "to": len(req["tools"]), "budget_tokens": budget})
        return req

    def transform_response(self, msg, ctx):
        st = ctx["episode"]
        for c in msg.get("tool_calls") or []:
            st.setdefault("called", []).append(c["function"]["name"])
            if c["function"]["name"] not in st.get("kept", []) and c["function"]["name"] in st.get("catalog_names", []):
                st["full_catalog_restored"] = True
        return msg


@register
class AdaptivePrune(Intervention):
    """R3.5 candidate: k4 for single-operation requests, k8 for explicit multi-step language."""
    name, hypothesis, level = "adaptive_prune", "R3.5", 2

    def transform_request(self, req, ctx):
        st = ctx["episode"]
        if st.get("full_catalog_restored"):
            return req
        core = set(self.params.get("core", ["read_file", "write_file", "list_files", "run_python"]))
        tools = _tools(req)
        if "kept" not in st:
            query = next((m["content"] for m in req["messages"] if m["role"] == "user"), "") or ""
            low = " " + query.lower() + " "
            complex_markers = (" then ", " and ", "both ", "sum", "total", "multiple", "after ", "before ", "invoice", "order")
            k = 8 if any(x in low for x in complex_markers) else 4
            docs = {t["function"]["name"]: _words(_tool_text(t)) for t in tools}
            st["kept"] = sorted(core & set(docs)) + [n for n, _ in _bm25(_words(query), docs, k) if n not in core]
            st["catalog_names"] = list(docs)
            st["adaptive_k"] = k
        keep = set(st["kept"]) | set(st.get("called", []))
        req = copy.deepcopy(req)
        before = len(_tools(req))
        req["tools"] = [t for t in _tools(req) if t["function"]["name"] in keep]
        ctx["edits"].append({"op": "adaptive_prune", "from": before, "to": len(req["tools"]), "k": st.get("adaptive_k")})
        return req

    def transform_response(self, msg, ctx):
        st = ctx["episode"]
        for c in msg.get("tool_calls") or []:
            st.setdefault("called", []).append(c["function"]["name"])
            if c["function"]["name"] not in st.get("kept", []) and c["function"]["name"] in st.get("catalog_names", []):
                st["full_catalog_restored"] = True
        return msg


def build(spec):
    """spec: list of names or {"name":..., params...}"""
    out = []
    for s in spec or []:
        if isinstance(s, str):
            out.append(REGISTRY[s]())
        else:
            s = dict(s)
            out.append(REGISTRY[s.pop("name")](**s))
    return out
