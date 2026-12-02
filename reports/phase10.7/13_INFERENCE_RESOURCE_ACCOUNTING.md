# Inference resource accounting

Historical totals: A/D 13,275 tokens and 33 turns; E/F 12,320 tokens and 32 turns. Tokens per success: A 6,637.5, D 13,275, E 821.3, F 821.3. Model turns per success: A 8.5, D 17, E/F 1.07. Wall seconds per success: A 38.56, D 76.81, E 4.89, F 5.03. Failed-task expenditure dominates A/D; E/F avoid those failures.

Fresh: D 16,723 tokens / 8 successes; E 18,173 / 9. Escape and general have zero successes, so per-success metrics are undefined. MASI itself added no model calls; trajectory changes account for differences.
