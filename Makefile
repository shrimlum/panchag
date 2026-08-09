# Minimal root Makefile for common workflows.
.PHONY: test vet swiss-setup swiss-test run run-swiss docker-build compose-up compose-down smoke govulncheck

test:
	go test ./...

vet:
	go vet ./...

swiss-setup:
	./scripts/setup-swisseph.sh

swiss-test:
	CGO_ENABLED=1 SE_EPHE_PATH=$(CURDIR)/third_party/swisseph/ephe go test -tags swiss ./...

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

docker-build:
	podman build -t panchang-api:local . 2>/dev/null || docker build -t panchang-api:local .

compose-up:
	$(COMPOSE) up --build -d

compose-down:
	$(COMPOSE) down

# Local API smoke: Podman/Compose forces REQUIRE_SWISS=true (Swiss image).
# Set AUTH_DISABLED=true in .env for /v1 without an IdP.
smoke: compose-up
	@echo "waiting for API..."
	@for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do \
		curl -sf http://127.0.0.1:8080/live >/dev/null && break; \
		sleep 2; \
	done
	curl -sf http://127.0.0.1:8080/live | grep -q ok
	curl -sf http://127.0.0.1:8080/ready | grep -q ready
	curl -sf "http://127.0.0.1:8080/v1/license" | grep -q AGPL
	curl -sf "http://127.0.0.1:8080/v1/panchang/daily?lat=27.7172&lon=85.324&tz=Asia/Kathmandu&date=2024-01-15" | grep -q tithi
	@echo "smoke ok (REQUIRE_SWISS enforced by compose)"

govulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...
