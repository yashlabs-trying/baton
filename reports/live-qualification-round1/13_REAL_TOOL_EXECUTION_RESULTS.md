# Real tool execution results

Local shared executor: read_file, write_file, list_files, get_number. All arms used the same executor and verifier.

| Class | Result |
|---|---|
| Single-tool read/write | pass all arms |
| Sequential lookup | pass all arms |
| Parallel reads | pass all arms |
| Missing file handling | pass all arms |
| Structured write | pass all arms |
| Exact-byte copy | Gemini failed all arms (omitted trailing newline); Haiku passed |
| List-then-copy | Gemini failed all arms; Haiku passed |

The identical per-arm outcomes mean no Baton-induced tool execution difference. Composio external app tools were **not executed** (0 connected accounts).
