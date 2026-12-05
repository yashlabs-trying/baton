#!/usr/bin/env bash
# Plain HTTP requests against a running Baton. Requires curl.
#   BATON_TOKEN=dev-token bash requests.sh
set -euo pipefail
URL="${BATON_URL:-http://127.0.0.1:8080}"
AUTH="Authorization: Bearer ${BATON_TOKEN:?set BATON_TOKEN}"
MODEL="${BATON_MODEL:-qwen2.5-0.5b-instruct}"

echo "== health";   curl -fsS "$URL/healthz"; echo
echo "== models";   curl -fsS "$URL/v1/models" -H "$AUTH"; echo
echo "== chat";     curl -fsS "$URL/v1/chat/completions" -H "$AUTH" -H "Content-Type: application/json" \
  -d "{\"model\":\"$MODEL\",\"messages\":[{\"role\":\"user\",\"content\":\"Hello\"}]}"; echo
echo "== stream";   curl -fsSN "$URL/v1/chat/completions" -H "$AUTH" -H "Content-Type: application/json" \
  -d "{\"model\":\"$MODEL\",\"stream\":true,\"messages\":[{\"role\":\"user\",\"content\":\"Hello\"}]}"
echo "== tool call"; curl -fsS "$URL/v1/chat/completions" -H "$AUTH" -H "Content-Type: application/json" \
  -d "{\"model\":\"$MODEL\",\"messages\":[{\"role\":\"user\",\"content\":\"Weather in Paris?\"}],
       \"tools\":[{\"type\":\"function\",\"function\":{\"name\":\"get_weather\",\"parameters\":{\"type\":\"object\",
       \"properties\":{\"city\":{\"type\":\"string\"}},\"required\":[\"city\"]}}}]}"; echo
echo "== unauthenticated (expect 401)"
curl -s -o /dev/null -w "%{http_code}\n" "$URL/v1/chat/completions" -H "Content-Type: application/json" -d '{}'
