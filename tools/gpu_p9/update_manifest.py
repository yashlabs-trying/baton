import hashlib
import json
from pathlib import Path

base = Path(r"reports/phase9/evidence")
manifest = {
    "source": "c30a255",
    "phase8": "bc8728e",
    "qual4_branch": "qualification/phase8-9-causal",
    "qual4_source_fix": "gateway allowlist wiring",
    "spend_round25_inr": 0.0105,
    "total_spend_inr": 5.67,
    "gpu": True,
    "gpu_provider_cost": "not supplied; externally billed",
    "files": {},
}
for path in sorted(base.rglob("*")):
    if not path.is_file() or path.name == "manifest.json":
        continue
    rel = path.relative_to(base).as_posix()
    manifest["files"][rel] = hashlib.sha256(path.read_bytes()).hexdigest()
with open(base / "manifest.json", "w", encoding="utf-8", newline="\n") as f:
    json.dump(manifest, f, indent=1)
    f.write("\n")
print(len(manifest["files"]), "files")
