# Premium model schema validation

Sonnet 5.5, 4 cases ? 3 arms (text, tool, multi-turn, structured), 12 calls:
- 12/12 HTTP 200.
- Tool case produced one `get_weather` call with arguments `{"city":"Paris"}` in all arms.
- Structured case returned valid JSON (`{"ok":true}`) in all arms.
- Multi-turn tool history accepted; no gateway rejection.
- Direct/LiteLLM report usage cost; Baton returns token usage without cost.

Premium spend small (~?1.7). No premium parallel or streaming case was run; mark NOT TESTED.
