# LiteLLM reversal experiment

**NOT RUN.** Arm G is prepared with `restore_root_ap_false` using the frozen manifest schema. The corrected proxy replaces the whole parameters object, preserving manifest order; it is not an append operation.

The exact historical LiteLLM 1.111.1 wheel/source was not installed in this phase. The reversal must verify rendered-prompt and token-ID identity, not only JSON semantic equality.
