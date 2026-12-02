# Failure root-cause matrix

CONFIRMED: direct schema removal changes Qwen generation from literal backslash-n to actual newlines (F/A); MASI reproduces F's effective input and success (E/F); disabled Baton matches direct behavior.

CONFIRMED: fresh failures include model-invented undeclared tools (`run_function`, `call_function`), rejected before delivery; not a MASI-specific defect.

UNRESOLVED: fresh generalization (+1/16), escape and general zero-floor, LiteLLM reversal, exact weight revision, per-task GPU attribution.

PRODUCTION DEFECT: frozen `main.go` sets `ModelOverride=profile.BackendModel`, preventing MASI raw-body activation; E required a qualification profile copy.
