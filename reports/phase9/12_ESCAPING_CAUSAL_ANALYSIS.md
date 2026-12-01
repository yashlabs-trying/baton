# Escaping causal analysis

24 tasks double-escaped in Baton native and normal in LiteLLM: Baton 0/24, LiteLLM 23/24. LiteLLM 1.111.1 direct and proxy preserved a fixed double-escaped response; no client normalization. Null vs missing prompt identical. Therefore the source is upstream generation or an uncaptured path, not proven LiteLLM normalization. Confidence: **UNRESOLVED**. Do not add global escaping replacement.
