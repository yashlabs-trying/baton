# Phase 13 achievements preserved

- Phase 13 head `283bcf7` (production candidate `357b142`) is an ancestor of the Phase 13.5 head `7207142`:
  yes. No Phase 13 commit was reverted or rewritten; the scanner, skeleton decode,
  body reader, prompt-hash streaming, schema cache, Gemini translator and original-contract validation are intact.
- Phase 13.5 commits on top (9):
  - b06e874 feat(routing): backend cache evidence, replica telemetry and expected_completion policy
  - 2d1b12e fix(routing): evidence invalidates warm credit instead of discounting it; uncached telemetry backlog
  - 006eaba feat(gateway): memory admission charging processing cost with a bounded FIFO wait
  - 8154f86 test(gateway): make the memory-admission FIFO grant order observable
  - 3df4618 feat(schema): explicit nullable dialect shared by the validator and Gemini translation
  - 81ae1ac feat(gateway): stop regenerations that cannot change the outcome
  - f378a8e test(gateway): confirmed upstream termination after client cancellation
  - d173f0e fix(schema): resolve local JSON Pointer $refs in the authoritative validator
  - 7207142 test(schema): original-contract oracle and Phase 13.5 schema corpus classification
- Large-request gains measured again against the pre-Phase-13 build (gateway-added p50 over direct, c=1, this run):
  - 1MiB: Phase 13 64.0% less, Phase 13.5 (mechanisms off) 65.0% less
  - 8MiB: Phase 13 75.2% less, Phase 13.5 (mechanisms off) 78.3% less
- Full preservation tables: report 18. All measurements are local: one 2-vCPU, 8 GiB cloud workspace (go1.24.7) with client, gateway and mock upstream co-located on loopback. No GPU, no paid API, no live model inference.
