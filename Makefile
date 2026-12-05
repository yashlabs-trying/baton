.PHONY: build test race vet verify release bench differential fixtures live-cpu docker clean

GO ?= go

build:
	$(GO) build ./...
	$(GO) build -trimpath -ldflags "-s -w" -o bin/baton ./cmd/gateway
	$(GO) build -trimpath -ldflags "-s -w" -o bin/batonctl ./cmd/gatewayctl

test:
	$(GO) test ./...

race:
	CGO_ENABLED=1 $(GO) test -race ./...

verify:
	bash scripts/verify.sh

release:
	bash scripts/build_release.sh

vet:
	$(GO) vet ./...

bench:
	$(GO) test ./internal/parser -run '^$$' -bench . -benchmem
	BATON_BENCH=1 $(GO) test ./internal/gateway -run 'TestHotPathLatency|TestBufferingTTFT' -v

fixtures:
	python3 tools/genfixtures/gen_parser_fixtures.py
	python3 tools/reference/template_equiv.py

differential:
	$(GO) build -o /tmp/batonctl ./cmd/gatewayctl
	python3 benchmarks/differential/run_differential.py --batonctl /tmp/batonctl

live-cpu:
	bash research/benchmarks/agent/run_live_eval.sh

docker:
	docker build -t baton-gateway:dev .

clean:
	rm -rf bin .gocache .tmp
