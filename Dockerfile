# Multi-stage production image: Swiss Ephemeris (CGO) + panchang API.
# Build: docker build --build-arg SOURCE_COMMIT=$(git rev-parse HEAD) -t panchang-api .
# Run:   see docker-compose.yml

FROM golang:1.26-bookworm AS build

RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential git ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Fetch/build Swiss Ephemeris into third_party/swisseph (gitignored locally).
RUN ./scripts/setup-swisseph.sh

ENV CGO_ENABLED=1
RUN go build -tags "swiss otel" -trimpath -ldflags="-s -w" -o /out/panchang-api ./cmd/api

FROM debian:bookworm-slim AS runtime

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system --gid 65532 nonroot \
    && useradd --system --uid 65532 --gid nonroot --home /app --shell /usr/sbin/nologin nonroot

WORKDIR /app

COPY --from=build /out/panchang-api /app/panchang-api
COPY --from=build /src/third_party/swisseph/ephe /app/ephe
COPY data /app/data

ENV HTTP_ADDR=:8080 \
    SE_EPHE_PATH=/app/ephe \
    FESTIVAL_RULES_DIR=/app/data/festivals \
    REQUIRE_SWISS=true \
    AUTH_DISABLED=false

# Commit this image was built from; GetLicense links to its source (AGPL).
ARG SOURCE_COMMIT=""
ENV SOURCE_COMMIT=${SOURCE_COMMIT}

USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/panchang-api"]
