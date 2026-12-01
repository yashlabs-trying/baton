# Tool schema complexity

From 3,000 schemas: 2,782 unique; total schema bytes 3.15 MB; p50 449 B; p95 3,438 B; max 127,790 B; p95 nesting depth 8; p95 properties 20; p95 required 5. 257 use union constructs, 677 use `additionalProperties`, 2 use `$ref`, 1 uses `nullable`.

The corpus contains long descriptions, large enums, nested objects and a 127 KB schema, making it a realistic stress set for tool-schema transport.
