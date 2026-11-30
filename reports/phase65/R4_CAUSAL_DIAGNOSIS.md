# R4 causal diagnosis

Date: 2026-11-30. Read-only use of the existing GPU evidence:
`C:\Users\yashs\baton\reports\phase3` (not modified).

## 1. The five sealed-addfn failures

All five traces have the same shape. Example `A-sealed-addfn-0.jsonl`, turn 1:

```json
{
  "role": "assistant",
  "content": "<tool_call>\n{\"name\": \"write_file\", \"arguments\": {\"path\": \"sealed_lib_0.py\", \"content\": 'def existing():\n    return 1\n\ndef answer_0():\n    return 200'}}\n</tool_call>",
  "tool_calls": []
}
```

- The model selected `write_file` correctly. Tool selection is not the failure.
- The `content` value uses a Python single-quoted string inside an otherwise
  JSON-like envelope. The envelope is not valid JSON.
- vLLM's native parser returned `tool_calls: []` and exposed the block as text.
- The task verifier requires the written file to contain both functions. It never
  ran, so the verifier is correct.
- The same argument-generation defect occurs in all five `sealed-addfn-0..4`
  traces; only names/values differ.

## 2. Condition-by-condition causal chain

| Condition | Observed | Why |
|---|---|---|
| A direct native | 0/5 | vLLM parser rejects the single-quoted argument; block becomes content |
| B direct raw | 0/5 | Upstream Hermes parser also fails to produce a call |
| F Baton native | 0/5 | Native path sees no tool call; content is forwarded; no R4 trigger |
| E Baton raw + R4 | 0/5, 3 gateway errors | Baton's Hermes scanner hits `'`, classifies `unexpected_token`, emits a failed candidate, then R4 spends one extra model call; the regenerated call is malformed again |

`qwen_E.json` records 20/25 success, 3 gateway errors, 67 turns, 55.32 s; the
three errors are `addfn-0`, `addfn-3`, `addfn-4` with message
`raw tool call was not complete` (`unexpected_token`). The diagnosis document
records +7.739 s and 2 extra turns for E versus B, with **0 additional successes**.

## 3. Why R4 did not fix it

1. The raw parser stopped at the first single quote. `Arguments` was empty and
   the generated repair/regeneration prompt was generic ("previous response did
   not contain a valid tool call").
2. Regeneration changes the sampling path but not the model's serialization
   habit. At temperature 0.1 it can repeat the same single-quote form.
3. R4 is broad: it triggers on any invalid call, including deterministic syntax
   defects that a local transformation can fix without inference.
4. Native F never reaches recovery because the malformed block is ordinary
   content, not a tool-call candidate.

## 4. Correct hierarchy (implemented for the raw path)

1. Valid response: pass unchanged.
2. Unambiguous syntax defect: deterministic conversion with strict grammar
   (`internal/parser/pyliteral.go`), then revalidate JSON and schema.
3. Schema-invalid response: classify (unknown tool, missing field, wrong type).
4. Ambiguous or semantically wrong: abstain or opt-in bounded inference.
5. No budget: typed failure.

## 5. Changes made

- Added restricted Python-literal conversion, used for Hermes envelopes on the
  raw path. No eval, no expression interpretation, no global quote replacement,
  duplicate keys rejected, depth/size bounded.
- Preserved the complete malformed envelope in the parser so repair can inspect
  it (`internal/parser/hermes.go`, `stSkipToTag` + `appendBlockPart`).
- Recorded the conversion as an R2 repair; metrics and session rows store only
  structural evidence.
- **Regeneration is now off by default** (`configs/baton.yaml`, Docker, SGLang).
  It remains available per request/condition as an explicit opt-in.
- `reliability.regeneration` and `backend.max_retries` are mutually exclusive at
  startup: one request-wide recovery budget, not two stacked layers.

## 6. Result and remaining gap

| Item | Result |
|---|---|
| Five recorded fixture envelopes recovered deterministically | **5/5** (`TestRecoverRecordedAddFnFailures`) |
| Raw-path end-to-end test with the same single-quote form | pass (`TestRawPythonLiteralRepair`) |
| Originally valid JSON modified | never (converter only runs when strict decode fails, and tests pin valid input unchanged) |
| R4 enabled by default | no |
| Native F content-envelope recovery | **not implemented**; the native path still needs an explicit, bounded content-tool-call detector before F can improve |
| Real-agent success after the fix | **not verified on GPU**; the five tasks are now development-visible and cannot be sealed evidence |

No claim is made that the five GPU tasks now pass end-to-end. Fixture repair
success is reported separately from verified agent success.
