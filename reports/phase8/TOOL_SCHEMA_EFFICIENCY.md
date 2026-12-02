# Tool schema efficiency

Round 1 corpus: 3,000 tools, 2,782 unique schemas; p50 449 B, p95 3.4 KB, max 127.8 KB. Phase 8 transport cost remains selective; Responses/other engines copy schemas only when translating. No schema-selection or dedup mechanism was added because removing tools can break correctness and no independent recall verifier exists. A future optional selector must preserve access to required tools and be validated live.
