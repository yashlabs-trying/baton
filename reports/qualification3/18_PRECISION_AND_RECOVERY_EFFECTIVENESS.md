# Precision and recovery effectiveness

## Natural defects (Q2)

- Repair arm = no-repair arm: 78/78, 0 fixes, 0 regressions.
- R1/R2 did not activate on recoverable natural defects in the corpus.

## Injected and negative controls (local)

- Malformed JSON, duplicate keys, truncation, invalid Unicode, trailing garbage
  are covered by fixtures/fuzz; rejected or repaired deterministically.
- Repair options are structural only; no value invention.
- Negative controls ensure single-quote/control-char repair does not corrupt
  valid raw strings or paths.

## Q3 opt-in double-escape repair

- Tool/field allowlist only; default off.
- Abstains on `\d`, doubled backslashes, paths and mixed escapes.
- Positive/negative/scope tests pass.
- No GPU task evidence; activation frequency on real Qwen output unknown.

## Raw gateway errors

Q2 raw: two undeclared-tool rejections and two incomplete envelopes. These are
classed as correct protective rejection or invalid output detection, not
corruption. They remain task failures and are not fixed by Q3.

## Verdict

Recovery is a correctness safeguard with **no measured natural-task benefit**.
It is not useless, but its maintenance cost is not justified by Q2 success data.
Keep it opt-in; do not claim it improves agent outcomes.
