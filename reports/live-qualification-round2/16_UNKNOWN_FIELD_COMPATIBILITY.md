# Unknown field compatibility

- Request with `"foo":"bar"`: Direct 200, LiteLLM 200, Baton **400** (`json: unknown field "foo"`).
- Baton's `DecodeOpenAIChatRequest` uses `DisallowUnknownFields`.
- Classify: harmless unknown metadata likely; some fields could be dangerous (`base_url`, credentials, unsupported behavior).
- Recommendation: strict default + explicit allowlist/config for known harmless SDK/provider extensions; never unrestricted forwarding. A small compatibility policy is a P1 migration blocker.
