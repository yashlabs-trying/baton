# Zero-extra-inference failure prevention

Prevented/standardized without another model call:
- Gemini schema silent weakening -> explicit rejection.
- Responses outbound stateless translation.
- Unknown-field policy is explicit.
- Tool schema errors are machine-readable and marked not executed.

Not changed: deterministic repair remains inert on natural Q2 tasks; no evidence justifies expanding it. No automatic corrective inference was added.
