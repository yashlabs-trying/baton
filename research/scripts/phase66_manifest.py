import hashlib
import json
import os
from pathlib import Path

R = Path(r"C:\Users\yashs\baton-phase6-6")
REP = R / "reports/phase66"
B = REP / "gpu_bundle"


def sha(p):
    h = hashlib.sha256()
    with open(p, "rb") as f:
        for x in iter(lambda: f.read(1 << 20), b""):
            h.update(x)
    return h.hexdigest()


manifest = {
    "phase": "6.6",
    "base_commit": "eacc46acc697431cef843a96a3728a289263bb12",
    "branch": "feature/phase6.6-agent-efficiency",
    "worktree": str(R),
    "gpu_used": False,
    "q1_evidence": r"C:\Users\yashs\baton-qual1\reports\qualification1",
    "q2_manifest_sha256": sha(REP / "qualification2_manifest.json"),
    "q2_task_count": 160,
    "q2_bundle_sha256": sha(REP / "qualification2_gpu_bundle.tar.gz"),
    "q2_bundle_bytes": (REP / "qualification2_gpu_bundle.tar.gz").stat().st_size,
    "baton_linux_sha256": sha(B / "bin/baton"),
    "batonctl_linux_sha256": sha(B / "bin/batonctl"),
    "qwen_template_sha256": sha(R / "profiles/models/qwen2.5-7b-instruct-awq/chat_template.jinja"),
    "prompt_fixtures": {
        "baton_raw_sha256": sha(REP / "fixtures/baton_raw_prompt.txt"),
        "native_template_sha256": sha(REP / "fixtures/native_template_prompt.txt"),
    },
    "tests": {"go_test": "pass", "go_test_race": "pass", "batonbench_local": "pass"},
    "files": {},
}
for p in sorted(B.rglob("*")):
    if p.is_file():
        manifest["files"][str(p.relative_to(B))] = sha(p)
(REP / "reproducibility_manifest.json").write_text(json.dumps(manifest, indent=1), encoding="utf-8")

results = {
    "q1_agent": {
        "direct_native": 44, "litellm_native": 41, "baton_native": 44,
        "baton_raw_noregen": 67, "baton_raw_repair": 67, "tasks": 90,
        "raw_only": 23, "native_only": 0,
    },
    "large_body": {
        "100KiB": {"mock": 2718.2, "goref": 1250.6, "baton_old": 334.8, "baton_new": 261.0},
        "1MiB": {"mock": 351.8, "goref": 150.2, "baton_old": 55.8, "baton_new": 65.5},
        "4MiB": {"mock": 83.0, "goref": 40.0, "baton_old": 13.3, "baton_new": 21.6},
        "target_4MiB_rps": 30, "target_met": False,
    },
    "security": {"host_port_disclosure_fixed": True},
    "token_accounting": {"usage_source": True, "raw_usage_request": True},
}
(REP / "benchmark_results.json").write_text(json.dumps(results, indent=1), encoding="utf-8")
print("wrote", REP / "reproducibility_manifest.json")
