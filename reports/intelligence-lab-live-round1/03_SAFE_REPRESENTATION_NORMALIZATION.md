# Safe representation normalization

- `python_literal_json` was authorized as a Level 2 response-only transform for `write_file` targets ending in `.json`. It parses only lossless Python literals, rewrites to JSON, abstains on tuples/sets/bytes/non-string keys/NaN, and never executes input.
- Matched result: **8/24 vs 7/24** baseline; **1 intervention win, 0 baseline wins**, both-success 7, both-failure 16; difference **+4.17 pp**; exact McNemar p=1.0; Newcombe 95% CI **[-7.6%, +16.0%]**.
- Tokens: **96,951 vs 96,919**; calls: **67 vs 67**. It saved no physical attempt in aggregate because the one recovered task was not on a retry path.
- Four literal rewrites occurred; **three still produced semantically wrong values**. The normalization did not manufacture correctness and did not introduce a false acceptance in this sample.
- The historical offline evidence remains the stronger motivation: 59 Python-literal failures and 12/18 candidates that would pass after semantic-preserving serialization. This round confirms only one live recovery.

**Classification: PROMISING SCREENING RESULT; zero extra inference; needs adversarial negative controls and Stage C replication.**
