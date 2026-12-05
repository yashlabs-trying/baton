# Go (standard library)

No SDK needed: Baton speaks the OpenAI Chat Completions wire format.

```bash
BATON_TOKEN=dev-token go run ./examples/go
```

Expected output: one non-streaming and one streaming line. The program shows
the two things a client must do: send `Authorization: Bearer <token>`, and,
for streams, read `data:` lines until `data: [DONE]`.
