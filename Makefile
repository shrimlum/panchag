# Minimal root Makefile for common workflows.
.PHONY: test vet swiss-setup swiss-test run run-swiss docker-build compose-up compose-down compose-purge smoke cache-warm govulncheck proto proto-lint

# Buf + Connect codegen (requires: buf, protoc-gen-go, protoc-gen-connect-go on PATH).
proto:
	buf generate

proto-lint:
	buf lint

# Cap package compile/test parallelism so low-memory Podman VMs (~2GiB) do not OOM
# on heavy deps (go-redis, tzf). Override: make test GO_TEST_P=4
GO_TEST_P ?= 1

test:
	go test -p $(GO_TEST_P) ./...

vet:
	go vet ./...

swiss-setup:
	./scripts/setup-swisseph.sh

swiss-test:
	CGO_ENABLED=1 SE_EPHE_PATH=$(CURDIR)/third_party/swisseph/ephe go test -p $(GO_TEST_P) -timeout 20m -tags swiss ./...

# Bare host run uses fake ephemeris unless -tags swiss. Prefer `make smoke` (Podman).
run:
	@echo "hint: for Swiss + REQUIRE_SWISS=true use 'make smoke' (Podman)" >&2
	go run ./cmd/api

run-swiss:
	CGO_ENABLED=1 SE_EPHE_PATH=$(CURDIR)/third_party/swisseph/ephe REQUIRE_SWISS=true go run -tags swiss ./cmd/api

# API with OTLP instrumentation (set OTEL_ENABLED=true).
run-otel:
	go run -tags otel ./cmd/api

# Prefer Podman when available.
COMPOSE ?= $(shell command -v podman >/dev/null 2>&1 && echo "podman compose" || echo "docker compose")
CURL ?= curl -sf --connect-timeout 2 --max-time 10

# Commit recorded in images so GetLicense links to the matching source.
export SOURCE_COMMIT ?= $(shell git rev-parse HEAD 2>/dev/null)

docker-build:
	podman build --build-arg SOURCE_COMMIT=$(SOURCE_COMMIT) -t panchang-api:local . 2>/dev/null || \
		docker build --build-arg SOURCE_COMMIT=$(SOURCE_COMMIT) -t panchang-api:local .

compose-up:
	$(COMPOSE) up --build -d

compose-down:
	$(COMPOSE) down

# Stop stack, remove volumes, prune dangling images (saves disk before rebuild).
compose-purge:
	-$(COMPOSE) down -v --remove-orphans 2>/dev/null
	@if command -v podman >/dev/null 2>&1; then \
		podman image prune -f 2>/dev/null || true; \
		podman builder prune -f 2>/dev/null || true; \
	fi

# Purge old containers/images then deploy fresh stack + smoke.
smoke: compose-purge compose-up
	@echo "waiting for API..."
	@for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do \
		$(CURL) http://127.0.0.1:8080/live >/dev/null && break; \
		sleep 2; \
	done
	$(CURL) http://127.0.0.1:8080/live | grep -q ok
	$(CURL) http://127.0.0.1:8080/ready | grep -q ready
	$(CURL) -X POST -H 'Content-Type: application/json' -d '{}' \
		http://127.0.0.1:8080/panchang.v1.MetaService/GetLicense | grep -q AGPL
	$(CURL) -X POST -H 'Content-Type: application/json' \
		-d '{"location":{"lat":27.7172,"lon":85.324,"tz":"Asia/Kathmandu","date":"2024-01-15"}}' \
		http://127.0.0.1:8080/panchang.v1.PanchangService/GetDaily | grep -q tithi
	$(CURL) -X POST -H 'Content-Type: application/json' -d '{}' \
		http://127.0.0.1:8080/panchang.v1.MuhurtaService/ListPurposes | grep -q application_submit
	@echo "smoke ok (REQUIRE_SWISS enforced by compose)"
	@echo "hint: run 'make cache-warm' to prefill diaspora hub festivals in Redis"

# Prefill Redis via Kathmandu festivals/month (current + next year), then verify key count.
cache-warm:
	COMPOSE='$(COMPOSE)' ./scripts/cache-warm.sh

govulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...
