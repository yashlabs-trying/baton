# JavaScript / TypeScript (OpenAI SDK)

```bash
cd examples/javascript
npm install
BATON_TOKEN=dev-token node chat.mjs
```

Expected output: one non-streaming and one streaming line (see
[`../python/README.md`](../python/README.md)). Verified with `openai` 7.71.0
on Node 22. In TypeScript the same `new OpenAI({ baseURL, apiKey })` applies.
