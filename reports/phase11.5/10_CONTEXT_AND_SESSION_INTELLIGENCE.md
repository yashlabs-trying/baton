# Context and session intelligence

Actual context replay over 354 requests / 166 sessions of vLLM-reported prompt tokens:

- byte heuristic: MAE 54.15% (n=166)
- session anchored: MAE 8.50% (n=159)
- session calibrated: MAE 2.75% (n=29)
- legacy 16B/token lower-bound violations: 0/354

The 2.75% figure is the small calibrated subset, not a universal claim. Session state is keyed by tenant + model + session; older completions cannot overwrite newer observations. Cache estimates are advisory.
