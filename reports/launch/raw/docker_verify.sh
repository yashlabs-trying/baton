#!/usr/bin/env bash
# Container verification. The build stage needs two extra lines here (sandbox CA);
# everything else is the committed Dockerfile, applied by sed so drift is impossible.
set -uo pipefail
cd /tmp/wt
R=/tmp/dockv; rm -rf $R; mkdir -p $R
sed '/^WORKDIR \/src$/a COPY .sandbox-ca.crt /tmp/ca.crt\nRUN cat /tmp/ca.crt >> /etc/ssl/certs/ca-certificates.crt' Dockerfile > $R/Dockerfile.sandbox
diff Dockerfile $R/Dockerfile.sandbox > $R/dockerfile.diff; echo "dockerfile_diff_lines=$(grep -c '^>' $R/dockerfile.diff)" | tee $R/summary.txt
# unmodified attempt (expected to fail here only because of the proxy)
timeout 300 docker build -t baton:unmodified . > $R/build_unmodified.log 2>&1; echo "unmodified_build exit=$?" | tee -a $R/summary.txt
tail -5 $R/build_unmodified.log > $R/build_unmodified_tail.txt
docker build -f $R/Dockerfile.sandbox -t baton:release --build-arg COMMIT="$(git rev-parse --short HEAD)" . > $R/build.log 2>&1; echo "sandbox_build exit=$?" | tee -a $R/summary.txt
docker image inspect baton:release --format '{{.Id}} size={{.Size}} user={{.Config.User}} entrypoint={{.Config.Entrypoint}} ports={{.Config.ExposedPorts}}' | tee -a $R/summary.txt
docker run --rm baton:release -version | tee -a $R/summary.txt
docker run --rm --entrypoint /usr/local/bin/batonctl baton:release version | tee -a $R/summary.txt
docker run --rm --entrypoint /usr/local/bin/batonctl baton:release configcheck -config /app/configs/baton.docker.yaml > $R/configcheck.txt 2>&1; echo "image_configcheck exit=$?" | tee -a $R/summary.txt
docker rm -f baton-v >/dev/null 2>&1
docker run -d --name baton-v --network host -e BATON_TOKEN=dev-token \
  -v "$PWD/examples/quickstart/baton.yaml:/app/configs/quickstart.yaml:ro" baton:release -config /app/configs/quickstart.yaml > /dev/null
NO_START=1 BATON_TOKEN=dev-token bash scripts/smoke_quickstart.sh > $R/smoke.txt 2>&1; echo "container_quickstart_smoke exit=$?" | tee -a $R/summary.txt
t0=$(date +%s%N); docker stop --time 20 baton-v > /dev/null; t1=$(date +%s%N)
echo "graceful_stop exit_code=$(docker inspect baton-v --format '{{.State.ExitCode}}') ms=$(( (t1-t0)/1000000 ))" | tee -a $R/summary.txt
docker logs baton-v > $R/container.log 2>&1
grep -q dev-token $R/container.log && echo "token_in_log=YES" | tee -a $R/summary.txt || echo "token_in_log=no" | tee -a $R/summary.txt
docker rm baton-v > /dev/null
# compose
(cd examples/docker && BATON_TOKEN=dev-token BATON_IMAGE=baton:release docker compose up -d --no-build) > $R/compose_up.log 2>&1; echo "compose_up exit=$?" | tee -a $R/summary.txt
for i in $(seq 50); do curl -fs http://127.0.0.1:8080/readyz >/dev/null && break; sleep 0.2; done
BATON_TOKEN=dev-token bash examples/curl/requests.sh > $R/compose_requests.txt 2>&1; echo "compose_requests exit=$?" | tee -a $R/summary.txt
(cd examples/docker && BATON_TOKEN=dev-token BATON_IMAGE=baton:release docker compose down) > $R/compose_down.log 2>&1; echo "compose_down exit=$?" | tee -a $R/summary.txt
for f in deploy/docker-compose.yaml examples/docker/docker-compose.yaml; do BATON_TOKEN=x docker compose -f $f config -q; echo "compose_config $f exit=$?" | tee -a $R/summary.txt; done
BATON_TOKEN=x docker compose -f deploy/docker-compose.yaml --profile gpu config -q; echo "compose_config deploy --profile gpu exit=$?" | tee -a $R/summary.txt
