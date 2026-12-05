# Launch announcements — drafts, not published

Prepared for Baton `0.3.0-rc.1`. **Nothing here has been posted.** Every number
is taken from `reports/release-candidate/CLAIMS_ALLOWED.md` and
`docs/benchmarks/`; each draft states that live numbers come from the
qualification build. Banned words checked: revolutionary, world's fastest,
unbeatable, production-proven, blazing, game-changing. Replace
`https://github.com/yashlabs-trying/baton` only if the repository moves.

---

## 1. Short descriptions

**One line (GitHub description, 122 characters):**
A lightweight, agent-native AI inference gateway built for low overhead, reliable tool calling and efficient AI workloads.

**25 words:**
Baton is a single Go binary between AI agents and self-hosted models that validates tool calls before delivery and uses about 25 MiB of memory.

**50 words:**
Baton is an open-source gateway for agent traffic to self-hosted models
(vLLM, SGLang, llama.cpp). It validates every tool call against the
request's schema, makes invalid model output explicit, returns error codes
agents can act on, and enforces tenants and limits — matching direct vLLM
throughput with about 25 MiB of memory.

---

## 2. GitHub release

Title: **Baton v0.3.0-rc.1 — first public release candidate**

Body: `.github/release-notes/v0.3.0-rc.1.md` (used automatically by the
release workflow).

---

## 3. Show HN

**Title:** Show HN: Baton – a small gateway that validates LLM tool calls before your agent sees them

**Text:**

Hi HN. Baton is an open-source (Apache-2.0) gateway that sits between AI
agents and the inference servers you run yourself — vLLM, SGLang, llama.cpp or
anything OpenAI-compatible.

I built it because agent traffic breaks assumptions that chat traffic doesn't.
An agent turn calls the model dozens of times, declares many tools, streams
partial output, and then executes whatever tool call comes back. The layer in
front of the model is the natural place to answer questions like: is this
tool call even valid JSON? Does it match the schema the agent declared? If the
model called a tool that doesn't exist, should the agent get a 502?

What Baton does:

- Buffers streamed tool-call fragments, parses them with a strict JSON
  scanner (duplicate keys, bad numbers, truncation are detected, not guessed),
  validates them against the request's JSON Schema, then releases them
  together. Text still streams immediately.
- Invalid model output gets an explicit policy: returned unchanged but flagged
  in headers (default), rejected with 422, or regenerated before anything is
  sent.
- Status codes mean one thing each: 422 bad model output, 429 per-credential
  limit, 503 gateway full, 504 deadline, 502 upstream failure — plus a header
  saying whether the request reached the model, so the agent knows whether a
  retry is safe.
- Tokens → tenants → tool allowlists, rate and concurrency limits, upstream
  cancellation when the client disconnects, content-free logs.

What it doesn't do: it doesn't make inference faster. On a live benchmark
(vLLM 0.34.0, Qwen2.5-7B-AWQ, one 16 GB GPU) it matched direct vLLM throughput
and added about 1 ms to median time-to-first-token at one client. Bifrost was
tied with it on latency and throughput (Bifrost's median TTFT was a bit lower
at 16–32 clients); the difference was memory: about 25 MiB for Baton vs about
300 MiB for Bifrost and 550 MiB for a default LiteLLM proxy.

On 30 agent tasks it changed no outcomes by default. An opt-in repair for one
model-specific failure (a whole file written with literal \n escapes) took
that model from 20/60 to 32/60 — and applying the same rule in the client
gave the same result, so I'm careful not to call it a general improvement.

It's a public beta: live evidence covers one model family on one GPU type,
and the release build itself hasn't been re-run on a GPU (it passed a
regression gate against the qualified build). Everything — raw data, failed
experiments, the claims I decided not to make — is in the repo.

Quick start without a GPU (mock upstream included):
https://github.com/yashlabs-trying/baton

I'd especially like benchmark reports from other models and GPUs, including
ones where Baton does worse.

---

## 4. X (Twitter)

**Single post (≤ 280 characters):**

Baton is open source: a small Go gateway between AI agents and self-hosted models. It validates every tool call against its schema before delivery, gives errors agents can act on, and matched direct vLLM throughput with ~25 MiB RAM in our tests.
https://github.com/yashlabs-trying/baton

**Thread:**

1/ Baton v0.3.0-rc.1 is out as a public beta: an agent-native inference gateway for models you host (vLLM, SGLang, llama.cpp). One static Go binary, one dependency, Apache-2.0.
https://github.com/yashlabs-trying/baton

2/ The problem: agents execute whatever tool call comes back. Malformed JSON, a tool that doesn't exist, an argument of the wrong type — something has to notice before the call runs, and the agent needs to know what happened.

3/ Baton buffers streamed tool-call fragments, parses them strictly (duplicate keys and truncation are detected, never guessed), validates them against the schema the agent sent, then releases them together. Text still streams immediately.

4/ Invalid output gets an explicit policy: delivered unchanged with diagnostic headers (default), rejected with 422, or regenerated before any byte is sent. 502 only ever means the upstream failed.

5/ Live test (vLLM 0.34.0, Qwen2.5-7B-AWQ, 1× RTX 2000 Ada): same throughput as direct vLLM, +1 ms median TTFT at 1 client. Tied with Bifrost on latency/throughput (Bifrost slightly lower median TTFT at 16–32 clients). Gateway RAM: ~25 MiB vs ~300 MiB and ~550 MiB.

6/ It does not make inference faster, and the live numbers are from the qualification build. Methodology, raw data and failed experiments are all in the repo.

7/ Beta caveats: one model family, one GPU type so far. Benchmark reports from your hardware — especially where Baton loses — are the most useful contribution right now.

---

## 5. LinkedIn

I've open-sourced Baton, a lightweight gateway for AI agents that run on
self-hosted models.

Agent workloads are different from chat: many model calls per task, many
tools, streaming, and tool calls that get executed against real systems.
Baton sits between the agent and the inference server (vLLM, SGLang,
llama.cpp) and makes that boundary predictable:

• every tool call is parsed strictly and validated against the agent's schema
  before it is delivered;
• invalid model output is handled by an explicit policy instead of surfacing
  as a generic gateway error;
• each HTTP status has one meaning, and a header tells the agent whether a
  retry is safe;
• credentials map to tenants with tool allowlists and limits.

In live tests on vLLM with a 7B model it delivered the same throughput as
calling vLLM directly, added about 1 ms to median time-to-first-token at low
concurrency, and used about 25 MiB of memory. It does not make inference
faster, and the results cover one model family on one GPU so far — the
repository includes the methodology, raw data and the limits of that evidence.

It's a public beta under Apache-2.0. Feedback and benchmark reports from other
hardware and models are very welcome:
https://github.com/yashlabs-trying/baton

---

## 6. Technical article (draft)

**Title:** What a gateway should guarantee about LLM tool calls

Most AI gateways were designed around chat: a request goes in, text comes out,
and the gateway's job is routing, keys, budgets and caching. Agents change
the shape of the traffic. A single agent task makes dozens of model calls,
declares tens or hundreds of tools, streams partial output, and then
*executes* the model's tool calls against files, shells and APIs. The
interesting question at the gateway is no longer only "where should this
request go?" but "what is this tool call allowed to look like when it reaches
the agent, and what does each failure mean?"

Baton is my answer to that question for self-hosted models. This article
describes the guarantees it makes, how they are implemented, and what we
measured — including where it did not help.

**1. A tool call is a transaction.** When a model streams a tool call, its
arguments arrive as fragments. Forwarding them as they come means the agent
may see half a call, or a call that turns out to be invalid JSON. Baton
streams text immediately but buffers tool-call fragments. At the end of the
model's turn it parses each call with a strict byte-level scanner — duplicate
keys at any depth, non-RFC-8259 numbers, invalid UTF-8 and truncation are
errors, never resolved by "last key wins" — validates the arguments against
the schema the client declared, and only then releases the calls together.
A state machine enforces the ordering: commit happens before the first
tool-call byte, and nothing is retried or regenerated once any byte reached
the client.

**2. Invalid output needs a policy, not an accident.** Models produce invalid
calls: an undeclared tool, a string where the schema wants an integer. An
early version of Baton answered those with HTTP 502. A live qualification
showed why that was wrong: calling vLLM directly, the agent would have
received the call and recovered; through the gateway, the turn ended with a
generic upstream error. Baton now makes the choice explicit. By default the
call is delivered exactly as the model produced it, flagged with
`X-Baton-Invalid-Output: delivered` and an error code, so the agent recovers
as it would without a gateway. Operators who prefer to block can choose
`reject` (HTTP 422 with the violations) or bounded regeneration.

**3. One status, one meaning.** 422 means the model's output was unusable. 429
means this credential should slow down. 503 means the gateway is full. 504
means a deadline passed. 502 means the upstream failed — and
`X-Baton-Dispatch` says whether the request was ever sent, which is the
difference between a safe retry and a duplicated side effect.

**4. Keep the hot path small.** Admission (auth, rate limit, concurrency) runs
before the body is read. The body is scanned once; large strings are lifted
out of the typed decode instead of being copied. When the client names the
served model, its own bytes are forwarded upstream; when it uses an alias, only
the model member is spliced in place. A profile had shown 79% of CPU on 1 MiB
aliased requests spent re-encoding JSON; the splice took that case from 92 to
353 requests/s in a gateway-only test.

**5. What we measured.** On a live setup (vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ,
one RTX 2000 Ada 16 GB) Baton matched direct vLLM throughput from 1 to 32
clients and added 1 ms to median time-to-first-token at one client. Bifrost
was tied with it on latency and throughput — its median TTFT was lower at 16
and 32 clients — while Baton used about 25 MiB of memory against about 300
MiB. A default single-worker LiteLLM proxy added 24–256 ms. On 30 agent tasks,
Baton in its default configuration changed no outcome. An opt-in repair for
one failure pattern of this model (whole files emitted with literal `\n`
escapes) improved verified success from 20/60 to 32/60, and the same rule
applied in the client did exactly as well: the value is in the rule, not in
where it runs.

**6. What it does not do.** Baton does not make inference faster, does not
execute or sandbox tools, and does not claim that a schema-valid call is the
right action. Its evidence covers one model family on one GPU type, and the
release build was verified against the qualified build with a regression gate
rather than re-run on a GPU. Those limits are written down next to the
results, together with the experiments that failed.

The code, the raw data and a GPU-free quick start are at
https://github.com/yashlabs-trying/baton. Benchmark reports from other models
and hardware, especially unfavourable ones, are the most useful thing you can
send.

---

## 7. Onboarding announcement (pinned issue or discussion)

**Title:** Welcome — start here

Thanks for looking at Baton. A few pointers:

- **Try it in five minutes, no GPU:** `docs/getting-started/quickstart.md`
  runs Baton in front of a bundled mock upstream and walks through a normal
  request, streaming, a tool call, an invalid tool call and error handling.
- **Put it in front of vLLM:** `docs/getting-started/first-deployment.md`.
- **Understand the guarantees:** `docs/architecture/request-lifecycle.md`.
- **Read the evidence:** `docs/benchmarks/` summarizes it; `reports/` holds the
  raw data, including failed experiments.

How to help right now:

1. **Benchmark reports** from models, GPUs and inference servers we have not
   measured — use the *Benchmark report* issue template. Results where Baton
   is slower or less useful are just as valuable.
2. **Integration reports**: an agent framework or server working (or not)
   behind Baton.
3. **Docs**: if a command in the docs did not work for you, open an issue
   with what you ran and what happened.

Before writing code, please read `CONTRIBUTING.md` and open an issue for
anything beyond a small fix. Security issues go through private reporting
(`SECURITY.md`), not public issues.
