# Native content-envelope recovery

## Problem

On native responses the model can emit a valid Hermes envelope in ordinary
assistant content with `tool_calls: []`. Baton previously forwarded that text and
never committed a tool call.

## Implemented (opt-in, bounded)

`reliability.native_content_recovery` defaults to **false**. When enabled:

- Non-streaming: if no native tool calls and the **entire** content is exactly one
  `<tool_call>…</tool_call>` envelope, parse it, validate the declared tool and
  JSON Schema, then commit it as a tool call; the envelope text is removed.
- Streaming `strict_full`: same recovery before commit, while content is still
  buffered; buffered text is suppressed when recovered. In ordinary `strict`
  streaming, content may already be delivered, so no retroactive rewrite is
  attempted.
- Ordinary prose, examples, multiple envelopes, unknown tools, malformed
  arguments, or any ambiguity are rejected/abstained.
- No eval, no argument invention, no valid-native-call modification.
- Recovery is recorded as an R2 repair and bounded by existing depth/size limits.

Files: `internal/parser/pyliteral.go` (`ParseToolEnvelope`,
`RecoverContentToolCall`), `internal/gateway/nonstream.go`, `stream.go`,
`internal/controlplane/config.go`.

## Tests

| Test | Result |
|---|---|
| Exact valid native envelope | recovered, correct tool |
| Single-quoted envelope | recovered via restricted converter |
| Prose containing an example envelope | **not** recovered |
| Multiple/trailing envelopes, malformed body | rejected |
| Valid native tool call | unchanged |
| Envelope config default | off |
| Config enables recovery | accepted |

## Limitations

- No GPU/real-model effectiveness validation; Q2 arm H is optional and must not
  be enabled by default.
- Streaming strict mode cannot repair delivered content by design.
- Native content detection is intentionally narrow.
