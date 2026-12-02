# Failure root-cause analysis

Confirmed: strict-schema Qwen generation produced literal-backslash failures; direct transformation and production MASI both reached 15/16. Fresh failures were model/task-limited; escape/general floors prevented non-inferiority measurement. Gateway advantage is Python LiteLLM proxy overhead vs native Go Baton. Cache-routing and external tools remain unresolved because there was one backend and zero connected Composio accounts.
