# 11 Model applicability and abstention

Mode: `schema_intelligence.mode: recover`. Commit `4334c4d`, code in `internal/gateway/masirecover.go`.

## Predicate (deterministic, cost only on tool-call responses)

The request is regenerated once with the MASI representation only if every condition holds:
- the first response is schema-valid and native (non-streaming);
- it contains a tool call with a free-text string argument (`type: string`, with no `enum`, `const`, `pattern` or `format`);
- that argument has no real line break;
- it contains a literal backslash-n followed by two spaces or a tab (escaped indentation).

## Abstention (the first response is kept)

Recovery abstains, and the first response is returned unchanged, when:
- the backend does not forward raw bytes, or is the wrong runtime;
- the profile's own abstentions apply (`tool_choice`, `strict`, `response_format`, unenforced keywords);
- the regeneration errors, returns no tool call, fails the original contract, or still carries the signature.

Headers: `X-Baton-Schema-Outcome` takes one of `recovered`, `recovery_rejected_kept_original`, `recovery_error_kept_original`, `recovery_no_call_kept_original` or `recovery_abstained`. The metric is `baton_masi_recovery_total`.

## Detector evidence (`evidence/model_applicability_results.jsonl`)

All 811 recorded trajectories from Phases 9 to 13.6 (1,229 tool calls): **290 flagged, all failed, 0 successes flagged.** On the 13.6 fresh trajectories in every arm: 0 flags.

## Counterfactual

Deterministic replay of recorded Direct-original (D) vs Direct-transformed (E) runs:

| Partition (16 tasks each) | Direct | Always-on MASI | Recover | Extra calls |
|---|---:|---:|---:|---:|
| Phase 12 historical | 2 | 15 | **16** | 14 |
| Phase 10.7 historical | 1 | 15 | **16** | 15 |
| Phase 12 fresh | 7 | 8 | **9** | 6 |
| Phase 10.7 fresh | 8 | 9 | 9 | 4 |
| Escape-literal (P12, P10.7) | 0 | 0 | 0 | 10 each (negative) |
| 13.6 fresh (27) | 10 | 7 | 10 (unchanged) | 0 |

Recovery avoids the regressions always-on MASI causes (q2_add_026, p10c_011), because unflagged requests are never changed. The assumption is that greedy replay is reproducible, which held at concurrency 1 in the recorded data but is not guaranteed.

**Status:** experimental, off by default. Live arm E is preregistered (report 25).
