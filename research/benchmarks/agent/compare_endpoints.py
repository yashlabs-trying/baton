import json, urllib.request

MODEL = "qwen2.5-7b-instruct-awq"

def post(url, body):
    req = urllib.request.Request(url, data=json.dumps(body).encode(),
                                 headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=120) as r:
        return json.loads(r.read())

prompt = open("/workspace/raw_addfn_prompt.txt").read()
msgs = json.load(open("/workspace/baton/tests/live/addfn_turn2.json"))

print("=== completions ===")
for i in range(3):
    r = post("http://127.0.0.1:8000/v1/completions",
             {"model": MODEL, "prompt": prompt, "max_tokens": 300, "temperature": 0.1})
    print(i, repr(r["choices"][0]["text"])[:600])

print("=== chat ===")
for i in range(3):
    r = post("http://127.0.0.1:8000/v1/chat/completions",
             {**msgs, "model": MODEL, "max_tokens": 300, "temperature": 0.1})
    m = r["choices"][0]["message"]
    print(i, "finish", r["choices"][0]["finish_reason"], "tools", json.dumps(m.get("tool_calls"))[:300],
          "content", repr((m.get("content") or ""))[:400])
