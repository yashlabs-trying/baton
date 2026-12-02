# Experimental methodology

GPU priority: runtime identity, historical A/D/E/F, fresh D/E, escape/general controls, then native prefix-cache probes. Generated code executed in the local WSL bwrap sandbox; inference was remote. Hosted tests used AICredits OpenAI Chat; Composio v3 was catalog/schema only. Local gateway benchmarks used a deterministic Go mock upstream. LiteLLM 1.111.1 was run as a one-worker local proxy. Evidence classes are labeled; simulations and prior Phase 11.5 data are not presented as new GPU measurements.
