# Cross-model tool intelligence

- Gemini sanitized: full 12/12 at 14,815 tokens/success; k8 12/12 at 8,108; k2 12/12 at 3,363. k8 saves 45.3% and k2 77.3% of tokens/success with no success loss.
- Qwen3-30B: full 11/12 at 54,391; k8 11/12 at 15,015 (-72.4%); k2 11/12 at 5,458 (-90.0%). One failure persisted in all arms.
- The pruning mechanism generalizes as an efficiency mechanism on these homogeneous catalogs; it did not improve success because the strong models were already near ceiling.
- Unsanitized Gemini full/k8 were 0/12 and 1/12 due to invalid function names; k2 12/12 because the shortlist avoided them. Do not call this an intelligence advantage; it is a catalog-validity interaction.
- k2's broader required-tool recall risk (78.3% overall, 60% multi-step) means these token savings are not a universal policy.
