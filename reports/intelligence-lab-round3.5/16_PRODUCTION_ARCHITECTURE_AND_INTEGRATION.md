# Production architecture and integration

Minimal evidence-supported design: immutable tool catalog version, authorization gate, recall-guarded k8 selector, stable shortlist, full-catalog restoration, original validation, bounded metrics. Optional guided JSON remains a separate capability profile requiring runtime/applicability checks. No additional LLM, embedding service, vector DB, Redis, or second transport. No production code changed; integration plan only.
