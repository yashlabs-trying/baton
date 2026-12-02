# MASI production activation

`tools/phase11/masi_binding_replay` on the frozen Phase 10.7 captures, the unmodified production profile, and a real `OpenAIBackend` with `ModelOverride=profile.BackendModel`:

- MASI applied **16/16** (previously abstained on the override).
- Outbound bytes equal recorded live Arm F **16/16**.
- Outbound bytes equal recorded live Arm E **16/16**.
- Equal to recorded Arm D **0/16**.
- HTTP 200 **16/16**.

This fixes the qualification-only-profile workaround at the production binding. It does not create new model evidence; the Phase 10.7 live result remains the behavioral evidence.
