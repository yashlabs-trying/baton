# JSON processing and history cost

The integration does not implement single-pass JSON decoding or incremental history reuse. The historical profile identified duplicate strict validation, `checkValid`, per-message RawMessage decoding and full-history marshaling as the main costs. They remain in the backlog; no unsafe parser replacement was attempted. `promptHash` still marshals full history where used.
