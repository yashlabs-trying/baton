# Recovery strategy comparison

| Strategy | Result |
|---|---|
| A deliver invalid call | direct/LiteLLM did; unsafe for external execution |
| B Baton rejection | correct detection, generic 502; no execution |
| C structured validation error | not implemented; Baton already emits useful details |
| D corrective inference | one Haiku attempt still invalid -> 0/1 recovered |
| E deterministic repair | not attempted; missing city cannot be invented safely |

Recommendation: keep rejection, return a structured 4xx/typed error, let harness retry within budget. Never invent values.
