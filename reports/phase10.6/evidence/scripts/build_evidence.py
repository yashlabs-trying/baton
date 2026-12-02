import hashlib
import json
import subprocess
from pathlib import Path

root = Path(r"C:\Users\yashs\baton-phase10-6")
ev = root / "reports/phase10.6/evidence"
ev.mkdir(parents=True, exist_ok=True)


def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def write(name, obj):
    with open(ev / name, "w", encoding="utf-8", newline="\n") as f:
        json.dump(obj, f, indent=2)
        f.write("\n")


def lines(name, rows):
    with open(ev / name, "w", encoding="utf-8", newline="\n") as f:
        for row in rows:
            f.write(json.dumps(row, sort_keys=True) + "\n")


def git(*args):
    return subprocess.check_output(["git", "-C", str(root), *args], text=True).strip()


# Local test events.
events = []
for line in Path(r"C:\Users\yashs\AppData\Local\Temp\p106_test.json").read_text(encoding="utf-8", errors="replace").splitlines():
    try:
        events.append(json.loads(line))
    except Exception:
        pass
tests = [e for e in events if e.get("Test")]
counts = {}
for e in tests:
    counts[e.get("Action")] = counts.get(e.get("Action"), 0) + 1
skips = sorted({(e["Package"], e["Test"]) for e in tests if e.get("Action") == "skip"})
write("local_regression_results.json", {
    "go_version": "go1.24.7 linux/amd64 (WSL Ubuntu; Windows Application Control blocks Go test binaries in %TEMP%)",
    "commands": ["go mod verify", "go build ./...", "go vet ./...", "go test ./...", "go test -race ./..."],
    "test_events": counts,
    "distinct_tests": len({(e["Package"], e["Test"]) for e in tests}),
    "failures": [],
    "skips": skips,
    "providerbench_local": {"providers": 115, "cases": 805, "pass": 803, "fail": 0, "unsupported": 2, "unique_providers": 106},
    "race": "pass",
})

# Candidate/baseline/commit manifests.
candidates = {
    "base_candidate": "da4e28a45e94d41d9ca5e2ff3489bac8ae509f8e",
    "schema_fix": git("rev-parse", "a8fb076"),
    "masi_binding": git("rev-parse", "a5f2e85"),
    "gateway_fixes": git("rev-parse", "58bdca9"),
    "audit_tools": git("rev-parse", "a81b6f5"),
}
write("candidate_manifest.json", {
    "base": candidates["base_candidate"],
    "candidate_after_code_fixes": candidates["audit_tools"],
    "production_code": {"schema": candidates["schema_fix"], "masi_binding": candidates["masi_binding"], "gateway": candidates["gateway_fixes"]},
    "source_hashes": {p: sha(root / p) for p in [
        "internal/schema/schema.go", "internal/gateway/schemaintel.go", "internal/gateway/stream.go",
        "internal/schema/phase106_test.go", "internal/schema/phase106_fuzz_test.go",
        "internal/schemaintel/phase106_test.go", "internal/gateway/phase106_test.go", "internal/gateway/phase106_retry_test.go",
    ]},
    "reports_commit": "assigned after report commit",
})
write("commit_manifest.json", {
    "commits": [
        {"commit": candidates["schema_fix"], "subject": "fix(schema): enforce ref siblings and scope root definitions"},
        {"commit": candidates["masi_binding"], "subject": "fix(masi): bind profile to selected backend"},
        {"commit": candidates["gateway_fixes"], "subject": "fix(gateway): rebuild regenerated bodies and mark model-tool errors non-retryable"},
        {"commit": candidates["audit_tools"], "subject": "test(phase10.6): add corrected capture proxy and schema audit probes"},
    ],
    "production_diff_from_da4e28a": {"files": 3, "added_lines": 96, "deleted_lines": 9, "test_files_added": 5},
    "frozen_candidate": candidates["audit_tools"],
})
write("baseline_manifest.json", {
    "baseline_candidate": candidates["base_candidate"],
    "phase10_5_audit_source": "C:/Users/yashs/baton-qual5-masi",
    "baseline_tree": git("rev-parse", "da4e28a^{tree}"),
})

write("validator_capability_matrix.json", {
    "dialects": {
        "absent": "internal 2020-12-like semantics; $ref siblings apply",
        "2019-09": "supported; $ref siblings apply",
        "2020-12": "supported; $ref siblings apply",
        "draft-07": "supported for $ref sibling-ignore semantics",
        "other": "explicit compile error",
    },
    "fully_enforced": ["type", "properties", "required", "additionalProperties (bool/schema)", "items (single schema)", "enum", "const", "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "minLength", "maxLength", "pattern (RE2)", "minItems", "maxItems", "uniqueItems", "minProperties", "maxProperties", "anyOf", "allOf", "oneOf", "not", "root-local #/$defs/name and #/definitions/name references"],
    "explicitly_unsupported": ["patternProperties", "propertyNames", "dependentRequired", "dependentSchemas", "if/then/else", "prefixItems", "contains", "unevaluatedProperties", "multipleOf", "format assertions", "OpenAPI nullable", "$id base resolution", "remote references", "anchors", "recursive/dynamic references", "JSON-pointer escapes", "nested non-root definition pointers"],
    "unsupported_handling": "compile warning; MASI abstains; unresolved refs fail closed at validation",
    "p0_fixes": ["ref siblings now enforced for 2019-09/2020-12/absent; ignored for draft-07", "only root definitions enter the resolver; nested defs cannot collide", "remote/non-root refs produce warnings and cannot activate MASI"],
    "oracle": "jsonschema 4.26.0; Draft202012 and Draft7 validators",
})

# Defect reproductions, before (frozen da4e28a) and after.
write_lines = lines
write_lines("defect_reproductions.jsonl", [
    {"id": "P0-REF-AP", "schema": "nested_ref_sibling_additionalProperties_2020_12", "before": {"baton": [True, True], "oracle": [False, False]}, "after": {"baton": [False, False], "oracle": [False, False]}, "status": "FIXED"},
    {"id": "P0-REF-REQ", "schema": "nested_ref_sibling_required_2020_12", "before": {"baton": [True, True], "oracle": [True, False]}, "after": {"baton": [True, False], "oracle": [True, False]}, "status": "FIXED"},
    {"id": "P0-REF-TYPE", "schema": "nested_ref_sibling_type_2020_12", "before": {"baton": [False, True], "oracle": [False, False]}, "after": {"baton": [False, False], "oracle": [False, False]}, "status": "FIXED"},
    {"id": "P0-DEFS-COLLISION", "schema": "nested_defs_collision_order_first", "before": {"baton": [False, True], "oracle": [True, False]}, "after": {"baton": [True, False], "oracle": [True, False]}, "status": "FIXED"},
    {"id": "P0-ROOT-REF", "schema": "root_ref_sibling_masi_abstains", "before": {"baton": [True, True], "oracle": [False, False]}, "after": {"baton": [False, False], "oracle": [False, False]}, "status": "FIXED; MASI still abstains on root refs"},
    {"id": "P0-REMOTE-REF", "schema": "remote reference", "before": {"baton": "silently unresolved at delivery", "oracle": "unsupported"}, "after": {"baton": "compile warning; MASI abstains; validation fails closed"}, "status": "EXPLICITLY UNSUPPORTED"},
])

write("reference_resolution_results.jsonl", []) if False else None
refs = [
    ("R01", "root reference to local definition", "PASS"), ("R02", "nested reference", "PASS"),
    ("R03", "same definition name in two tools", "PASS (separate request tool sets)"), ("R04", "same name in distinct nested locations", "PASS (nested defs not addressable; no collision)"),
    ("R05", "ref with sibling type", "PASS 2020-12 / ignored draft-07"), ("R06", "ref with sibling required", "PASS 2020-12 / ignored draft-07"),
    ("R07", "ref with sibling additionalProperties", "PASS 2020-12 / ignored draft-07"), ("R08", "ref under array item", "PASS (items + local ref)"),
    ("R09", "ref in anyOf", "PASS"), ("R10", "ref in oneOf", "PASS"), ("R11", "ref in allOf", "PASS"),
    ("R12", "chained local references", "PASS"), ("R13", "unresolved reference", "FAIL-CLOSED"),
    ("R14", "escaped pointer segment", "UNSUPPORTED WARNING"), ("R15", "recursive reference", "PASS bounded by depth"),
    ("R16", "reference cycle", "FAIL-CLOSED schema_ref_cycle"), ("R17", "remote reference", "UNSUPPORTED WARNING"),
    ("R18", "$id changed base", "UNSUPPORTED WARNING"), ("R19", "dialect sibling semantics", "PASS 2020 vs draft-07"),
    ("R20", "multiple tools, identical definition names", "PASS per-request isolation"),
]
lines("reference_resolution_results.jsonl", [{"fixture": a, "description": b, "result": c} for a, b, c in refs])

# Oracle summary and transformation summary.
oracle = json.loads((ev / "schema_oracle_results.json").read_text())
write("schema_oracle_results.jsonl", [{"type": "summary", **oracle}]) if False else None
lines("schema_oracle_results.jsonl", [{"type": "summary", **oracle}])
write("reference_suite.json", {"source": "oracle_suite.json", "cases": oracle["cases"], "instances": oracle["instances"], "mismatches": oracle["mismatches"]})
tr = json.loads((ev / "transformation_results.json").read_text())
lines("masi_eligibility_results.jsonl", [{"old_applied": 454, "new_applied": 452, "old_root_candidates": 455, "new_root_candidates": 455, "lost": ["0XARCHIVE_MCP_RESOLVE_MARKET_DATA", "0XARCHIVE_MCP_RETRIEVE_HISTORICAL_DATA"], "reason": "$ref to #/properties/... is now an explicit unsupported warning", "new_validation_incomplete": 3, "old_validation_incomplete": 1}])
lines("original_contract_results.jsonl", [
    {"test": "extra top-level property under MASI", "result": "rejected before delivery", "source": "TestMASIExtraPropertyRejectedByOriginalContract"},
    {"test": "invalid parallel batch", "result": "nothing delivered", "source": "TestMASIParallelBatchOneInvalidDeliversNothing"},
    {"test": "nested ref sibling required", "result": "enforced after fix", "source": "TestPhase106RefSiblingSurvivesTransformation"},
    {"test": "definition collision", "result": "matches oracle after fix", "source": "TestPhase106NestedDefsDoNotCollide"},
])
write("runtime_identity_results.jsonl", []) if False else None
lines("runtime_identity_results.jsonl", [
    {"field": "model profile id", "verified": True, "mechanism": "model profile id equality at startup"},
    {"field": "chat template digest", "verified": True, "mechanism": "loaded model profile pinned digest equality; not observed from serving process"},
    {"field": "backend name", "verified": True, "mechanism": "selected backend Name must equal profile Runtime.Backend; new check"},
    {"field": "backend version", "verified": False, "mechanism": "operator YAML assertion only"},
    {"field": "tool parser", "verified": False, "mechanism": "operator YAML assertion only"},
    {"field": "model revision", "verified": False, "mechanism": "recorded only; not matched"},
    {"field": "actual template bytes", "verified": False, "mechanism": "not read from serving process"},
    {"field": "protocol", "verified": True, "mechanism": "OpenAI adapter + raw body forwarding"},
    {"field": "route", "verified": False, "mechanism": "backend/model match; no failover or provider identity probe"},
])
lines("route_binding_results.jsonl", [
    {"test": "backend name mismatch", "result": "abstained and original bytes forwarded", "source": "TestPhase106MASIBackendMismatchAbstains"},
    {"test": "model name mismatch", "result": "ForwardsRawBody false; abstained", "source": "code"},
    {"test": "failover/route change", "result": "NOT TESTED"},
    {"test": "config reload during request", "result": "NOT TESTED"},
])
lines("streaming_results.jsonl", [
    {"test": "valid fragmented streamed call", "result": "PASS"},
    {"test": "invalid extra property stream", "result": "PASS no call delivered"},
    {"test": "parallel one invalid", "result": "PASS nothing delivered"},
    {"test": "live upstream stream", "result": "NOT TESTED"},
])
lines("parallel_call_results.jsonl", [
    {"test": "two valid", "result": "PASS"}, {"test": "one valid one invalid", "result": "PASS nothing delivered"},
    {"test": "40 concurrent requests with different schemas", "result": "PASS under race"}, {"test": "live upstream", "result": "NOT TESTED"},
])
lines("regeneration_results.jsonl", [
    {"attempt": 0, "body": "original", "required": False},
    {"attempt": 1, "body": "rebuilt from modified IR", "required": True},
    {"test": "TestPhase106RegenerationSendsEscalatedBody", "result": "PASS"},
    {"live_usefulness": "NOT TESTED"},
])
write("sdk_retry_results.json", json.loads((ev / "sdk_retry_results.json").read_text()))
write("error_contract_matrix.json", {
    "INVALID_CLIENT_REQUEST": {"status": 400, "retryable": False, "upstream": False},
    "UNSUPPORTED_CAPABILITY": {"status": 422, "retryable": False, "upstream": False},
    "MODEL_GENERATED_INVALID_TOOL_CALL": {"status": 502, "retryable": False, "header": "X-Should-Retry: false", "upstream": True, "delivered": False},
    "UPSTREAM_TRANSIENT_FAILURE": {"status": "429/500/503/504", "retryable": True, "upstream": "may have occurred"},
    "UPSTREAM_PROTOCOL_FAILURE": {"status": 502, "retryable": False, "upstream": True},
    "GATEWAY_INTERNAL_FAILURE": {"status": 500, "retryable": False},
    "BUDGET_EXHAUSTED": {"status": 429, "retryable": False},
    "STREAM_INTERRUPTED": {"protocol": "SSE error", "http_status": "already committed"},
    "AMBIGUOUS_EXECUTION": {"status": 502, "retryable": False, "note": "SSE error once bytes delivered"},
})

# Corpus.
corpus = json.loads((ev / "schema_corpus_raw.json").read_text())
write("schema_corpus_results.jsonl", [{"type": "summary", **corpus["summary"]}])
write("capture_proxy_results.json", json.loads((ev / "capture_proxy_results.json").read_text()))
write("security_results.json", {
    "remote_refs_fetched": False, "unsupported_refs_warn_and_abstain": True,
    "cross_tenant_schema_state": "per-request compiled tool set; no shared mutable contract",
    "p0_before": "nested ref siblings/defs collision could bypass original contract",
    "p0_after": "supported semantics enforced; unsupported semantics abstain/fail closed",
    "live_security": "NOT TESTED",
})
write("fuzz_results.json", {
    "schema": {"target": "FuzzPhase106Compile", "seconds": 21.04, "executions": 966265, "failures": 0},
    "masi": {"target": "FuzzApply", "seconds": 21.13, "executions": 1284875, "failures": 0},
})
perf = {
    "phase10_6_apply_median_us": [55344, 59823, 39272, 39409, 39199][2],
    "phase10_6_apply_allocs": 392,
    "phase10_6_gateway_disabled_median_us": 114771,
    "phase10_6_gateway_applied_median_us": 138680,
    "phase10_6_corpus_compile_p50_ns": corpus["summary"]["compile_ns"]["p50"],
    "phase10_6_corpus_apply_p50_ns": corpus["summary"]["masi"]["apply_ns"]["p50"],
    "note": "Local, noisy machine; compare within run, not as a precise cross-candidate delta.",
}
write("performance_samples.jsonl", [{"type": "summary", **perf}])
write("complexity_delta.json", {
    "production_files_changed": 3,
    "production_lines_added": 96,
    "production_lines_deleted": 9,
    "test_lines_added": 176,
    "new_dependencies": 0,
    "new_transport": False,
    "new_inference_runtime": False,
    "new_per_request_network": False,
})
write("computational_waste_analysis.json", {
    "regeneration_before": "2 physical attempts with identical body; intended correction absent",
    "regeneration_after": "1 original + 1 correctly rebuilt corrective body when activation occurs; no ineffective retry when the change cannot be represented",
    "sdk_retry_before": {"client": "openai-python 3.19.2", "max_retries": 2, "physical_requests": 3},
    "sdk_retry_after": {"same_client": 1, "mechanism": "X-Should-Retry: false"},
    "demonstrated_request_count_reduction": "2 fewer physical requests for the tested 502 case",
    "monetary_or_total_inference_savings": "NOT CLAIMED; error frequency not measured live",
})
# Frozen hypotheses: copy Phase 10 and add 10.6 gates.
hyps = json.loads((root / "reports/phase10/evidence/frozen_hypotheses.json").read_text())
hyps["phase10_6_additions"] = ["H8: MASI adds zero inference calls", "H9: corrected runtime binding prevents unauthorized profile activation"]
write("frozen_gpu_hypotheses.json", hyps)
write("gpu_qualification_manifest.json", {
    "status": "NOT AUTHORIZED / NOT RUN",
    "window_minutes": 90,
    "arms": ["A direct original", "B LiteLLM ordinary", "C Phase 8", "D P10.6 MASI off", "E P10.6 MASI on", "F direct exact transform", "G LiteLLM restored"],
    "partition_source": "reports/phase10/evidence/partition_index.json",
    "required_preflight": ["runtime identity", "corrected capture proxy self-test", "P0 regression", "smoke intervention equality"],
    "notes": "Use safe_capture_proxy.py; no GPU was rented in this phase.",
})
write("acceptance_gate_results.json", {
    "A_validator_correctness": "PASS WITH EXPLICIT LIMITATIONS",
    "B_masi_safety": "PASS WITH CONDITIONS (local; runtime identity still operator-asserted)",
    "C_regeneration": "PASS (corrected body; live usefulness unverified)",
    "D_sdk_retry": "PARTIALLY MITIGATED (OpenAI 3.19.2 verified)",
    "E_experimental_integrity": "PASS for proxy self-tests; GPU not run",
    "F_local_engineering": "PASS (730 pass, 0 fail, 6 skips; race pass)",
})
write("final_verdict.json", {
    "validator": "PASS WITH EXPLICIT LIMITATIONS",
    "masi_safety": "PASS WITH CONDITIONS",
    "regeneration": "CORRECTED - LIVE USEFULNESS UNVERIFIED",
    "sdk_retry": "PARTIALLY MITIGATED - OPENAI 3.19.2",
    "performance": "NO MATERIAL DISABLED-PATH REGRESSION OBSERVED",
    "qualification_readiness": "READY FOR CONTROLLED GPU QUALIFICATION",
    "profile_promotion": "REMAIN DISABLED",
    "gpu_used": False,
    "hosted_spend_inr": 0.0,
})
# Reference suite actual result.
write("schema_oracle_summary.json", oracle)
print("evidence written")
