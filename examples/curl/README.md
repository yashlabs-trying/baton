# curl

`requests.sh` sends a health check, a model listing, a chat completion, a
streaming completion, a tool-calling request and an unauthenticated request
(expect `401`).

```bash
BATON_TOKEN=dev-token bash examples/curl/requests.sh
```

Variables: `BATON_URL` (default `http://127.0.0.1:8080`), `BATON_TOKEN`,
`BATON_MODEL` (default `qwen2.5-0.5b-instruct`).
