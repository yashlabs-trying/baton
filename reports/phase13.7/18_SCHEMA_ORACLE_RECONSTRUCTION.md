# 18 Schema oracle reconstruction

**The 13.6 gap.** The Go oracle test skipped with "oracle inputs not set". The corpus was in the repository at `reports/phase12-ultimate5h/evidence/composio_schemas.jsonl` (1,000 schemas). Phase 13.5's `schema_corpus_p135.jsonl` holds only the per-schema metadata, not the schemas.

**Reconstruction.** Run `internal/schema TestP135ContractOracle` with:
- `P135_CONTRACT_CORPUS=<abs>/composio_schemas.jsonl`
- `P135_CONTRACT_INSTANCES=<decompressed contract_oracle_instances_ecma.jsonl.gz>`
- `P13_OUT=<existing dir>`

Paths must be absolute, because `go test` runs in the package directory.

| Set | Instances | json_schema agree | openapi agree | Unenforced keywords |
|---|---:|---:|---:|---|
| Full contract oracle (13.5 instances, current head) | 188,321 | 188,321 | 188,321 | none (13.5: propertyNames ×25) |
| propertyNames witnesses on the corpus (11 schemas, 25 locations) | 2,151 | 2,151 | 2,151 | none |
| Synthetic propertyNames / patternProperties suite (21 schemas), before `1d845b2` | 582 | 580 | 580 | patternProperties |
| Same suite after `1d845b2` | 582 | **582** | **582** | none |

**propertyNames in the corpus.** Of the 25 locations, 21 are `{"type":"string"}`, which every key satisfies, and 4 constrain the key length to 1–100. The 13.5 oracle never produced an instance whose verdict depended on the keyword. The targeted witnesses place satisfying and violating keys at every location, creating parents where needed; 1,036 of the 2,151 are invalid.

**Oracle:** python-jsonschema 4.26.0 (Draft 2020-12), with ECMA ASCII regex classes via `relabel.py`. Evidence: `evidence/schema_oracle_results.jsonl` and the witness files.
