# Phase 2 — Model Compatibility

## 1. Profiles

| Profile | Family | Path | Live evidence |
|---|---|---|---|
| `qwen2.5-0.5b-instruct` | Qwen2.5 | raw CPU (llama.cpp), native GPU | CPU tasks + protocol |
| `qwen2.5-7b-instruct-awq` | Qwen2.5 | native + raw GPU | 50-task causal matrix |
| `qwen2.5-coder-7b-instruct-awq` | Qwen2.5 | native GPU | smoke only; auto mode did not issue Hermes calls |
| `llama-3.1-8b-instruct-awq` | Llama 3.1 | native only | **BLOCKED** (no checkpoint/run) |

Profiles remain small YAML records: revision, template ownership/digest, parser syntax,
capabilities, recovery policy. No profile programming language or plugin system.

## 2. Template and parser ownership

- Qwen native: backend owns rendering; no gateway template call.
- Qwen raw: gateway owns the pinned 2,507-byte template; digest verified; template
  equivalence tested against `transformers.apply_chat_template`.
- Llama: native-only; no gateway-owned Llama template, so raw execution is explicitly
  unsupported until a byte-exact renderer and digest are added.
- Parser is Hermes for Qwen raw. Llama uses the backend's `llama3_json` parser. No
  universal regex/parser combines them.

## 3. Second-family decision

Llama 3.1 8B AWQ is the smallest viable second family on a 16 GB GPU and has a
vLLM-supported tool parser. A profile exists, but no checkpoint was downloaded or served
because no Phase 2 GPU budget was authorized for it. The integration requires no code
change; only a native profile and the same harness.

## 4. Limitations

- Only Qwen has verified live task results. One family is not cross-family evidence.
- The Coder checkpoint's auto-mode output used `<tools>` text and did not match Hermes;
  it was not forced into the matrix because that would be a parser mismatch, not a fair
  comparison.
- Reasoning formats are not implemented; no fabricated thinking/signature fields.
