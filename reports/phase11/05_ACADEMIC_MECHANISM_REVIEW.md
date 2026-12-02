# Academic mechanism review

For each mechanism: problem · why it works · computation eliminated · quality risk · gateway role · information needed · added latency · state · infrastructure · worth it?

**PagedAttention / RadixAttention (vLLM, SGLang).** Reuse KV of shared prefixes · attention state depends only on the prefix · prefill of the cached prefix · none · gateway cannot implement; can preserve byte stability and place sessions · prefix identity · none · engine KV · engine · yes, and it is the foundation for everything below.

**Preble (ICLR 2025).** Distributed prompt scheduling that co-optimizes prefix reuse and load (E2 exploit/explore) · single-replica caching ignores distribution · re-prefill on other replicas · none · **gateway-level placement** · prefix ownership + load · O(100 ns) in Baton · bounded session table · none extra · yes; Baton's cost model is a simpler variant.

**Consistent hashing with bounded loads (SODA 2018).** Affinity without overloaded owners · capacity cap moves only overflow · cold placements · none · placement · key + load · negligible · stateless (rendezvous) · none · yes; Baton first used a bounded-load guard, then replaced it with a cost model after simulation showed total-token bounds were too eager.

**Dynamo KV router cost.** Queue + uncached prefill minus overlap credit · completion-time proxy · cold prefill and queueing · none · placement · residency + load · negligible · index · events · adopted form, not infrastructure.

**Auditing Prompt Caching in LM APIs (ICML 2025).** Shared caches leak via timing · cache hits are faster · — · — · **gateway can scope caches per tenant** (`cache_salt`) · tenant identity · none · none · engine support · yes.

**Observation masking (JetBrains, NeurIPS 2025 DL4C).** Long noisy observations · older observations rarely needed · prefill of masked tokens · task-changing; masking also moves the prefix boundary each turn unless done from a fixed point · only with explicit agent authorization · message roles · low · none · none · not as a default; advisory share signal only.

**"Don't Break the Cache" (2026 preprint).** Agent cache strategies across providers · stable boundaries matter · cache writes on volatile content · none · detect prefix changes · prefix hashes · negligible · 2 hashes/session · none · yes (detection implemented).

**Prompt compression (LLMLingua), LLM summarization, model cascades (FrugalGPT).** All change what the model sees or which model answers; all add a model or a quality risk to the gateway. Rejected as defaults.

**Constrained decoding.** Engine-side guarantees of valid structure; interacts with MASI evidence; future research.
