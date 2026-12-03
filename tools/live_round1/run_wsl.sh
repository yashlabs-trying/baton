#!/usr/bin/env bash
set -euo pipefail
export AICREDITS_API_KEY=$(sed -n 's/^AICREDITS_API_KEY=//p' /mnt/c/Users/yashs/AppData/Local/Temp/opencode/live_round1.env | tr -d '\r')
export COMPOSIO_API_KEY=$(sed -n 's/^COMPOSIO_API_KEY=//p' /mnt/c/Users/yashs/AppData/Local/Temp/opencode/live_round1.env | tr -d '\r')
export PYTHONPATH=/mnt/c/Users/yashs/baton-qual3/tools/live_round1
exec /home/yashs/litellm-proxy-venv/bin/python "$@"

