#!/usr/bin/env bash
# Phase 6.5: isolated LiteLLM install. Version is pinned; source-commit equivalence
# is recorded as unverified because GitHub is unreachable from this host.
set -euo pipefail
ROOT=${ROOT:-/home/yashs/baton65-research}
VENV=${VENV:-$ROOT/venv-litellm}
python3 -m virtualenv "$VENV"
"$VENV/bin/pip" install --disable-pip-version-check -q --upgrade pip
"$VENV/bin/pip" install --disable-pip-version-check -q 'litellm[proxy]==1.111.1'
"$VENV/bin/python" -c 'import litellm, sys; print("litellm", litellm.__version__, "python", sys.version.split()[0])'
"$VENV/bin/pip" show litellm | sed -n '1,12p'
"$VENV/bin/pip" freeze > "$ROOT/logs/pip_freeze_litellm.txt"

