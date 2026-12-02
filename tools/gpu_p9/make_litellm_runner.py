import re
p = r"C:\Users\yashs\baton-phase6-6\benchmarks\claude_harness\qual2\agent_runner.py"
s = open(p, encoding="utf-8").read()
shim = '''import litellm\n\nclass _Completions:\n    def __init__(self, base, token):\n        self.base = base\n        self.token = token\n    def create(self, **kw):\n        kw["model"] = "hosted_vllm/" + kw["model"]\n        kw["api_base"] = self.base\n        kw["api_key"] = self.token\n        return litellm.completion(**kw)\n\nclass _Chat:\n    def __init__(self, base, token):\n        self.completions = _Completions(base, token)\n\nclass LiteClient:\n    def __init__(self, base, token):\n        self.chat = _Chat(base, token)\n'''
s = s.replace("from openai import OpenAI", shim)
s = re.sub(r"client = OpenAI\([^\n]*\)", "client = LiteClient(a.base_url, a.token)", s)
open(r"C:\Users\yashs\baton-qual4\tools\gpu_p9\agent_runner_litellm.py", "w", encoding="utf-8").write(s)
print("written")
