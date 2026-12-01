# Raw-path causal attribution

## The 23-task effect

Baton raw no-repair and deterministic repair both succeed on 67/90; native and
direct both succeed on 44/90. Raw wins 23 paired tasks and loses 0:
`add_021..035`, `config_046..055`, `sequential_081..083`.

These are exactly the tasks where the model must carry a prior tool result into
a second write. Create/fix tasks (single-turn or simple) do not differ.

## Request comparison

The pinned Qwen template in `profiles/models/qwen2.5-7b-instruct-awq` is
byte-identical to the HuggingFace `tokenizer_config.json` chat template for the
AWQ checkpoint (SHA-256 `cd8e9439…`, 2,507 bytes). Template is not the cause.

For the same two-turn conversation (read `add_021.py`, receive the result,
generate the next assistant turn):

| Representation | Prompt SHA-256 | Length | Arguments fragment |
|---|---|---:|---|
| Baton raw renderer / direct raw (arguments object) | `851c213a…` | 1,087 | `{"name":"read_file","arguments":{"path":"add_021.py"}}` |
| Native template with OpenAI arguments string | `e79a856c…` | 1,092 | `{"name":"read_file","arguments":"{\"path\":\"add_021.py\"}"}` |

The native wire format carries tool-call `arguments` as a **JSON string**. The
Qwen template applies `tojson` to that value, producing a double-encoded string
in the assistant history. Baton's raw renderer parses/keeps arguments as an
object. A local Jinja render with object arguments is byte-identical to Baton's
raw prompt (`equal=True`, 1,087 bytes), so this is a concrete request difference,
not a parser artifact.

Whether vLLM pre-parses the arguments before applying the native template could
not be inspected on the terminated pod. The observed task pattern (all 23 are
multi-turn post-tool-result writes) is consistent with the history encoding
difference; it does not prove it alone. The parser is not assumed responsible.

## Distinguishing generation from parsing

- CPU parser tests: Baton's Hermes parser and the Python raw parser both extract
  the same object arguments; native vLLM parser behavior is outside Baton.
- Baton raw's 5 context errors are parser/truncation failures, but context tasks
  failed in all arms; they do not explain the 23 wins.
- Deterministic repair changed zero outcomes, so the raw gain is not repair.
- The gain is not template-file drift.
- The remaining candidates are native history tool-call encoding, native endpoint
  tool parser, or a server-side generation constraint. Q2's direct raw arm and
  transcripts will separate them.

## Q2 matched arms

A direct native, B LiteLLM native, C Baton native, D **direct raw with the exact
Baton raw prompt**, E LiteLLM raw where supported, F Baton raw no-repair,
G Baton raw deterministic, H optional native-envelope recovery.

Direct raw uses the same Jinja template, tools, assistant arguments object,
generation parameters and verifier. Prompt hashes are recorded per call.

## Limitations

Q1 did not persist model transcripts, so an offline replay of the original 23
outputs is impossible. The parser replay harness is prepared for Q2, where each
runner now records prompt hashes, usage source and truncated transcripts.
No claim is made yet that Baton causes the raw improvement.
