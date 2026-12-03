# 02 Complete 27-task failure forensics

**Sources:**
- `evidence/phase13_6_task_forensics.jsonl`: 108 rows, each trajectory classified independently from its events and verifier output.
- `evidence/failure_first_divergence.jsonl`.
- `evidence/forensics_summary.json`.
- Tool: `tools/phase13_7/forensics/build.py`.

## Paired outcomes (27 tasks)

| Pair | Both | Arm-only | Ref-only | Neither | Exact McNemar p |
|---|---:|---|---|---:|---:|
| Direct vs LiteLLM | 10 | none | none | 17 | 1.0 |
| Direct vs Baton-off | 8 | none | c09, t01 | 17 | 0.5 |
| Direct vs Baton-MASI | 6 | c08 | c02, c09, c10, t01 | 16 | 0.375 |
| Baton-off vs Baton-MASI | 6 | c08 | c02, c10 | 18 | 1.0 |

- **All arms solved:** c01, c03, c06, c07, c11, r02.
- **All arms failed:** c04, c05, c12, d01–d06, l01–l03, r01, r03, t02, t03.

## Identity of the transparent path

Baton-off matches Direct on **23 of 27 tasks**: the same tool calls, tool results, prompt tokens and completion tokens. It differs only on c01, c09, d06 and t01, the four tasks where it hit an EOF, and each is identical up to the failed call. LiteLLM matches Direct on 26 of 27; d06 differs by one completion token.

Greedy decoding through Baton reproduced Direct exactly, so a run's counterfactual is Direct's recorded outcome. With transport removed, Baton-off scores **10/27, equal to Direct**.

## Failure classes per trajectory

| Class | Direct | LiteLLM | Baton-off | Baton-MASI |
|---|---:|---:|---:|---:|
| Model stopped before writing the artifact | 9 | 9 | 9 | 10 |
| Model wrote non-JSON (Python dict / prose) | 4 | 4 | 4 | 6 |
| Model wrong value | 3 | 3 | 2 | 2 |
| Model wrong solution (file written) | 0 | 0 | 0 | 1 |
| Transport (502 EOF) | 0 | 0 | 3 | 1 |
| Harness (verifier crashed on a list; t02) | 1 | 1 | 1 | 0 |

Harness and task defects that affect every arm:
- `run_python -I` caused 8–11 import failures per arm.
- l01–l03 are three identical tasks whose instruction says "first 9 characters ('line 137')", but that string is 8 characters long.
- The t02 verifier calls `.get` on a list.

## Schema enforcement

Schema enforcement caused no failures: no trajectory was rejected by validation.

## First divergence (stage numbers from the spec)

- **Baton-off:** stage 4/6 (upstream bytes or transport) on c01, c09, d06 and t01. Identical before the failed call.
- **Baton-MASI:** stage 3/7 (the MASI transform changes the rendered tools) causes divergence at stage 9 (model generation) at:
  - turn 1 on c02 and c08 (a different tool order: write-first vs test-first);
  - turn 3 on c09 and turn 2 on c10 (ended the turn after a passing scratch test, without writing `solution.py`);
  - turn 1 on t01 (ended after `lookup_record` without writing `answer.json`).

None of the MASI divergences involves escaping, the failure MASI was evidenced on.

## Cost of each family (fresh block, Direct unless stated)

| Family | Tasks | Tokens in failed trajectories | Gateway-controllable | Confidence |
|---|---:|---:|---|---|
| Stopped before artifact | 9 | 19,996 | No (needs task semantics) | STRONG EVIDENCE |
| Non-JSON output | 4 | 15,548 | Only via a client-authorized repair | STRONG EVIDENCE |
| Transport EOF (Baton-off) | 4 trajectories, 2 lost successes | 2,256 | Yes (fixed) | CONFIRMED |
| MASI perturbation | 4 lost, 1 gained | n/a | Yes (recover mode) | STRONG EVIDENCE |
| Harness `-I` import | all arms | 8–11 calls | Harness (fixed in live runner) | CONFIRMED defect, effect UNRESOLVED |
