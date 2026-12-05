# Model Profile Specification

A model profile pins everything that can change prompt bytes, tool syntax, or
recovery policy. Profiles are loaded at startup; template digests are verified.

## 1. File layout

```
profiles/models/<id>/
  profile.yaml
  chat_template.jinja        # copied from the pinned tokenizer_config.json
  tokenizer_config.json
  tokenizer.json
  config.json
  generation_config.json
  MANIFEST.json              # upstream file hashes and GGUF manifest
```

## 2. Fields

| Field | Required | Meaning |
|---|---|---|
| `id` | yes | Stable client-facing profile ID |
| `family` | yes | Renderer family (`qwen2.5` is the only raw-path renderer; any label for native-only profiles) |
| `revision` | yes | Checkpoint/revision description |
| `tokenizer_revision` | yes | Tokenizer provenance |
| `context_limit` | yes | Model max context (not enforced without a tokenizer; see limitations) |
| `tool_syntax` | yes | `hermes` for raw-path profiles; informational for native-only profiles |
| `parser` | yes | `hermes` |
| `chat_template` | conditional | Template file used by the raw path |
| `chat_template_sha256` | conditional | Required when a template is set; verified on load |
| `backend_model` | no | Model name sent to the backend |
| `capabilities.*` | yes | native parsing, structured output, raw completion, parallel calls, reasoning, tokenize |
| `recovery.*` | yes | repair/regen authorization and repair options |

Unknown YAML keys are rejected (`KnownFields(true)`).

## 3. Pinned raw-path profile

`qwen2.5-0.5b-instruct`:

- Template digest: `cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f`
- Context: 32768 (config.json); tokenizer reports 131072 and is not trusted for
  generation limits.
- Tool syntax: Hermes `<tool_call>{"name": ..., "arguments": {...}}</tool_call>`.
- Raw renderer validated byte-for-byte against `transformers.apply_chat_template`
  over 12 structured cases including tools, tool histories, parallel results,
  unicode, floats, and no-system prompts.

## 4. Exactly one renderer

- **Native path:** the backend owns rendering. Baton does not render and then also
  send a pre-rendered prompt.
- **Raw path:** Baton owns rendering with the pinned template. The backend receives a
  completion prompt, not chat messages.

This prevents silent double-rendering and makes template drift observable.

## 5. Adding a model

1. Fetch and hash tokenizer/config files; record in MANIFEST.json.
2. Extract `chat_template` from `tokenizer_config.json`; compute SHA-256.
3. Implement a renderer for the family, or declare the native path only.
4. Add parser syntax only if the raw path is required.
5. Add renderer equivalence cases to `tests/fixtures/template/cases.json` and run the
   Python reference generator.
6. Run the parser fixture corpus with at least the model's own syntax examples.
7. Do not claim support until a native run (GPU) or raw run (CPU) has been recorded.

## 6. Known limitations

- The raw path rejects multimodal content and `developer` roles.
- Token counts are not enforced against `context_limit` because no tokenizer is
  integrated into the hot path.
- Template equivalence is validated for the pinned Qwen2.5 template and a structured
  corpus, not universally for arbitrary user-supplied templates.
