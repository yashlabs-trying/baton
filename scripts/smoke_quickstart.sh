#!/usr/bin/env bash
# Runs the README quick start end to end and checks every documented result:
# normal request, streaming, tool call, invalid tool call (deliver), 401,
# unknown model, upstream down (502 + dispatch header), health, metrics and a
# clean SIGTERM stop. Needs bash, curl and python3 (standard library only).
#
#   scripts/smoke_quickstart.sh                    # uses bin/baton from `make build`
#   BATON=./baton scripts/smoke_quickstart.sh      # from an extracted release archive
#   BATON_URL=http://127.0.0.1:8080 NO_START=1 scripts/smoke_quickstart.sh
#                                                  # Baton already running (e.g. a container)
#
# Run from the repository or archive root. Exit status 0 only if every check passed.
set -uo pipefail
BATON="${BATON:-bin/baton}"
URL="${BATON_URL:-http://127.0.0.1:8080}"
MOCK_PORT="${MOCK_PORT:-8000}"
export BATON_TOKEN="${BATON_TOKEN:-dev-token}"
WORK="$(mktemp -d)"
fail=0; MOCK_PID=""; BATON_PID=""
cleanup() {
  [ -n "$BATON_PID" ] && kill "$BATON_PID" 2>/dev/null
  [ -n "$MOCK_PID" ] && kill "$MOCK_PID" 2>/dev/null
  rm -rf "$WORK"
}
trap cleanup EXIT
pass() { echo "PASS  $*"; }
bad()  { echo "FAIL  $*"; fail=1; }
waitfor() { for _ in $(seq 1 50); do curl -fs "$1" >/dev/null 2>&1 && return 0; sleep 0.1; done; return 1; }

python3 examples/quickstart/mock_upstream.py --port "$MOCK_PORT" > "$WORK/mock.log" 2>&1 &
MOCK_PID=$!
waitfor "http://127.0.0.1:$MOCK_PORT/health" || { echo "mock upstream did not start"; cat "$WORK/mock.log"; exit 1; }

if [ "${NO_START:-0}" != 1 ]; then
  "$BATON" -config examples/quickstart/baton.yaml > "$WORK/baton.log" 2>&1 &
  BATON_PID=$!
fi
waitfor "$URL/healthz" || { echo "baton did not start"; cat "$WORK/baton.log" 2>/dev/null; exit 1; }

AUTH=(-H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json")
TOOLS='[{"type":"function","function":{"name":"get_weather","description":"Get weather","parameters":{"type":"object","properties":{"city":{"type":"string"},"days":{"type":"integer"}},"required":["city","days"],"additionalProperties":false}}}]'
req() { # req <name> <json> -> writes $WORK/<name>.hdr/.body, echoes status
  curl -s -o "$WORK/$1.body" -D "$WORK/$1.hdr" -w '%{http_code}' "${AUTH[@]}" "$URL/v1/chat/completions" -d "$2"
}

s=$(req plain '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"Hello Baton"}]}')
[ "$s" = 200 ] && grep -q 'Hello from the mock upstream. You said: Hello Baton' "$WORK/plain.body" && pass "normal request" || bad "normal request ($s)"

s=$(req stream '{"model":"qwen2.5-0.5b-instruct","stream":true,"messages":[{"role":"user","content":"Hello Baton"}]}')
[ "$s" = 200 ] && grep -q '^data: \[DONE\]' "$WORK/stream.body" && grep -q '"finish_reason":"stop"' "$WORK/stream.body" && pass "streaming" || bad "streaming ($s)"

s=$(req tool "{\"model\":\"qwen2.5-0.5b-instruct\",\"messages\":[{\"role\":\"user\",\"content\":\"Weather in Paris?\"}],\"tools\":$TOOLS}")
[ "$s" = 200 ] && grep -q '"finish_reason":"tool_calls"' "$WORK/tool.body" && ! grep -qi '^x-baton-invalid-output' "$WORK/tool.hdr" && pass "valid tool call" || bad "valid tool call ($s)"

s=$(req toolstream "{\"model\":\"qwen2.5-0.5b-instruct\",\"stream\":true,\"messages\":[{\"role\":\"user\",\"content\":\"Weather in Paris?\"}],\"tools\":$TOOLS}")
[ "$s" = 200 ] && grep -q '"tool_calls"' "$WORK/toolstream.body" && grep -q '^data: \[DONE\]' "$WORK/toolstream.body" && pass "streamed tool call" || bad "streamed tool call ($s)"

s=$(req badargs "{\"model\":\"qwen2.5-0.5b-instruct\",\"messages\":[{\"role\":\"user\",\"content\":\"bad-args weather\"}],\"tools\":$TOOLS}")
[ "$s" = 200 ] && grep -qi '^x-baton-invalid-output: delivered' "$WORK/badargs.hdr" && grep -qi '^x-baton-error-code: schema_invalid' "$WORK/badargs.hdr" && pass "invalid tool call delivered and flagged" || bad "invalid tool call ($s)"

s=$(curl -s -o "$WORK/noauth.body" -w '%{http_code}' -H "Content-Type: application/json" "$URL/v1/chat/completions" -d '{}')
[ "$s" = 401 ] && grep -q '"code":"invalid_api_key"' "$WORK/noauth.body" && pass "401 without token" || bad "401 without token ($s)"

s=$(req nomodel '{"model":"nope","messages":[{"role":"user","content":"hi"}]}')
[ "$s" = 400 ] && grep -q '"code":"model_not_found"' "$WORK/nomodel.body" && pass "400 unknown model" || bad "400 unknown model ($s)"

s=$(curl -s -o /dev/null -w '%{http_code}' "$URL/readyz"); [ "$s" = 200 ] && pass "readyz" || bad "readyz ($s)"
curl -s "$URL/metrics" > "$WORK/metrics.txt"; grep -q '^baton_requests_total' "$WORK/metrics.txt" && pass "metrics" || bad "metrics"
curl -s "$URL/v1/models" > "$WORK/models.json"; grep -q '"qwen2.5-0.5b-instruct"' "$WORK/models.json" && pass "models" || bad "models"

kill "$MOCK_PID"; wait "$MOCK_PID" 2>/dev/null; MOCK_PID=""; sleep 0.2
s=$(req down '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}]}')
[ "$s" = 502 ] && grep -qi '^x-baton-dispatch: not_dispatched' "$WORK/down.hdr" && pass "502 upstream down, not dispatched" || bad "502 upstream down ($s)"
s=$(curl -s -o /dev/null -w '%{http_code}' "$URL/readyz"); [ "$s" = 503 ] && pass "readyz 503 when upstream is down" || bad "readyz when down ($s)"

if [ -n "$BATON_PID" ]; then
  kill -TERM "$BATON_PID"; wait "$BATON_PID"; rc=$?; BATON_PID=""
  [ "$rc" = 0 ] && grep -q '"msg":"shutting down"' "$WORK/baton.log" && pass "clean stop on SIGTERM" || bad "clean stop (exit $rc)"
  grep -q "$BATON_TOKEN" "$WORK/baton.log" && bad "token found in log" || pass "token absent from log"
  grep -q '"msg":"model_output_invalid"' "$WORK/baton.log" && pass "model_output_invalid log record" || bad "model_output_invalid log record"
  grep -q '"msg":"request_failed"' "$WORK/baton.log" && pass "request_failed log record" || bad "request_failed log record"
fi

[ $fail = 0 ] && echo "quick start smoke: all checks passed" || echo "quick start smoke: FAILED"
exit $fail
