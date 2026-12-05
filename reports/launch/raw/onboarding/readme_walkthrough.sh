set -x
# README "Installation" block, with the download replaced by a local copy (release not published yet)
VERSION=0.3.0-rc.1 OS=linux ARCH=amd64
cp srv/baton_${VERSION}_${OS}_${ARCH}.tar.gz srv/SHA256SUMS .
grep " baton_${VERSION}_${OS}_${ARCH}.tar.gz\$" SHA256SUMS | sha256sum -c -
tar xzf "baton_${VERSION}_${OS}_${ARCH}.tar.gz" && cd "baton_${VERSION}_${OS}_${ARCH}"
./baton -version
# README "Quick start" block, verbatim
python3 examples/quickstart/mock_upstream.py &          # OpenAI-compatible mock on 127.0.0.1:8000
sleep 0.5
export BATON_TOKEN=dev-token
./baton -config examples/quickstart/baton.yaml > baton.log &     # Baton on 127.0.0.1:8080 (log captured to read it below)
sleep 0.8
curl -s http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json" \
  -d '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"Hello Baton"}]}'
echo
# streaming, as the README describes ("Add "stream":true")
curl -sN http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json" \
  -d '{"model":"qwen2.5-0.5b-instruct","stream":true,"messages":[{"role":"user","content":"Hello Baton"}]}' | tail -3
# tool call and bad-args ("add a tools array", "put bad-args in the message")
T='[{"type":"function","function":{"name":"get_weather","parameters":{"type":"object","properties":{"city":{"type":"string"},"days":{"type":"integer"}},"required":["city","days"]}}}]'
curl -s http://127.0.0.1:8080/v1/chat/completions -H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json" \
  -d "{\"model\":\"qwen2.5-0.5b-instruct\",\"messages\":[{\"role\":\"user\",\"content\":\"Weather?\"}],\"tools\":$T}"; echo
curl -s -D - -o /dev/null http://127.0.0.1:8080/v1/chat/completions -H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json" \
  -d "{\"model\":\"qwen2.5-0.5b-instruct\",\"messages\":[{\"role\":\"user\",\"content\":\"bad-args\"}],\"tools\":$T}" | grep -i "x-baton"
# controlled error
curl -s http://127.0.0.1:8080/v1/chat/completions -H "Content-Type: application/json" -d '{}'; echo
# logs
cat baton.log
# clean stop, as the README says
kill %2
wait %2; echo "baton exit=$?"
tail -1 baton.log
kill %1
