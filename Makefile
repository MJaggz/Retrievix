SHELL := /bin/sh

BACKEND := ./cmd/retrievix
GO_PACKAGES := ./cmd/... ./internal/...
FRONTEND_DIR := web

.PHONY: fmt fmt-check backend-check test test-race build frontend-install frontend-check infra-check container-smoke benchmark profile ci run

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './web/*')

fmt-check:
	@test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './web/*'))" || (echo 'Go files need formatting'; exit 1)

test:
	go test $(GO_PACKAGES)

test-race:
	go test -race $(GO_PACKAGES)

backend-check: fmt-check
	go vet $(GO_PACKAGES)
	go test $(GO_PACKAGES)
	go test -race $(GO_PACKAGES)
	go build -o /tmp/retrievix $(BACKEND)

build:
	go build -o /tmp/retrievix $(BACKEND)

frontend-install:
	cd $(FRONTEND_DIR) && npm ci

frontend-check:
	cd $(FRONTEND_DIR) && npm ci
	cd $(FRONTEND_DIR) && npm run lint
	cd $(FRONTEND_DIR) && npm run typecheck
	cd $(FRONTEND_DIR) && npm run test -- --run
	cd $(FRONTEND_DIR) && npm run build
	cd $(FRONTEND_DIR) && npm run test:e2e

infra-check:
	docker compose -f deploy/docker-compose.yml config
	docker build -f deploy/Dockerfile .
	docker build -f deploy/frontend.Dockerfile .

container-smoke:
	./scripts/container-smoke.sh

benchmark:
	./scripts/run-benchmarks.sh

profile:
	RETRIEVIX_BENCH_DOCS=$${RETRIEVIX_BENCH_DOCS:-10000} go test ./internal/search -run '^$$' -bench BenchmarkBM25Search -cpuprofile cpu.out -memprofile mem.out

ci: backend-check frontend-check infra-check

run:
	go run $(BACKEND)
