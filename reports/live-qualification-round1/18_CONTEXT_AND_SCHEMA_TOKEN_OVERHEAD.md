# Context and schema token overhead

- 3,000 schemas total 3.15 MB; p95 3.4 KB per schema.
- A 25-tool set is roughly 25?100 KB before messages, enough to matter in hosted prompts.
- No paid 100/250/500/1000-tool prompt was sent; limit and cost could not be bounded cheaply.
- Composio tool results were not executed, so large-result token pressure is **NOT TESTED**.
- Baton does not deduplicate or summarize tool schemas; it preserves them.
