#!/usr/bin/env bash
# Warm festivals month (Connect) for each city in data/cache-warm-cities.tsv
# (current + next Gregorian year), then verify Redis panchang:daily:v2 key count.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
API_BASE="${API_BASE:-http://127.0.0.1:8080}"
REDIS_URL="${REDIS_URL:-redis://:panchang-dev@127.0.0.1:6379/0}"
REDIS_CLUSTER_ADDRS="${REDIS_CLUSTER_ADDRS:-}"
CITIES_FILE="${CACHE_WARM_CITIES:-$ROOT/data/cache-warm-cities.tsv}"
COMPOSE="${COMPOSE:-}"
TOKEN="${TOKEN:-}"

api_connect() {
  local procedure="$1"
  local body="$2"
  local args=(-sf --connect-timeout 2 --max-time 600
    -H "Content-Type: application/json"
    -d "$body"
    "${API_BASE}${procedure}")
  if [[ -n "$TOKEN" ]]; then
    args+=(-H "Authorization: Bearer ${TOKEN}")
  fi
  curl "${args[@]}"
}

if [[ ! -f "$CITIES_FILE" ]]; then
  echo "cities file not found: $CITIES_FILE" >&2
  exit 1
fi

# Collect non-comment data rows (skip header "name").
cities=()
while IFS=$'\t' read -r name lat lon tz _rest || [[ -n "${name:-}" ]]; do
  [[ -z "${name:-}" || "$name" =~ ^# ]] && continue
  [[ "$name" == "name" ]] && continue
  cities+=("${name}|${lat}|${lon}|${tz}")
done < "$CITIES_FILE"

n_cities="${#cities[@]}"
if [[ "$n_cities" -lt 1 ]]; then
  echo "no cities in $CITIES_FILE" >&2
  exit 1
fi

# ~700 keys per city × years (cushion under 2×365).
MIN_KEYS="${CACHE_WARM_MIN_KEYS:-$((n_cities * 700))}"

echo "waiting for API at ${API_BASE}..."
ready=0
for _ in $(seq 1 30); do
  if curl -sf --connect-timeout 2 --max-time 5 "${API_BASE}/ready" >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 2
done
if [[ "$ready" -ne 1 ]]; then
  echo "API not ready at ${API_BASE}/ready — run 'make smoke' or compose-up first" >&2
  exit 1
fi

today="$(date -u +%Y-%m-%d)"
Y="$(date -u +%Y)"
Y2=$((Y + 1))

# First city used for cluster timing fallback.
first_lat="" first_lon="" first_tz=""

i=0
for row in "${cities[@]}"; do
  i=$((i + 1))
  IFS='|' read -r name lat lon tz <<<"$row"
  if [[ -z "$first_lat" ]]; then
    first_lat="$lat" first_lon="$lon" first_tz="$tz"
  fi
  echo "[$i/$n_cities] $name (${lat},${lon} ${tz})"
  api_connect "/panchang.v1.PanchangService/GetFestivalsDay" \
    "{\"location\":{\"lat\":${lat},\"lon\":${lon},\"tz\":\"${tz}\",\"date\":\"${today}\"}}" >/dev/null
  for year in "$Y" "$Y2"; do
    for month in $(seq 1 12); do
      echo "  warming ${name} ${year}-$(printf '%02d' "$month")..."
      api_connect "/panchang.v1.PanchangService/GetFestivalsMonth" \
        "{\"location\":{\"lat\":${lat},\"lon\":${lon},\"tz\":\"${tz}\"},\"year\":${year},\"month\":${month}}" >/dev/null
    done
  done
done

count_keys_cli() {
  local pattern='panchang:daily:v2:*'
  if command -v redis-cli >/dev/null 2>&1; then
    local auth=""
    if [[ "$REDIS_URL" =~ redis://:([^@]+)@ ]]; then
      auth="${BASH_REMATCH[1]}"
    elif [[ "$REDIS_URL" =~ redis://[^:]+:([^@]+)@ ]]; then
      auth="${BASH_REMATCH[1]}"
    fi
    local hostport="${REDIS_URL#redis://}"
    hostport="${hostport#*@}"
    hostport="${hostport%%/*}"
    local host="${hostport%%:*}"
    local port="${hostport##*:}"
    if [[ -n "$auth" ]]; then
      if REDISCLI_AUTH="$auth" redis-cli -h "$host" -p "$port" PING 2>/dev/null | grep -qi pong; then
        REDISCLI_AUTH="$auth" redis-cli -h "$host" -p "$port" --scan --pattern "$pattern" 2>/dev/null | wc -l | tr -d ' '
        return 0
      fi
    else
      if redis-cli -h "$host" -p "$port" PING 2>/dev/null | grep -qi pong; then
        redis-cli -h "$host" -p "$port" --scan --pattern "$pattern" 2>/dev/null | wc -l | tr -d ' '
        return 0
      fi
    fi
  fi

  if [[ -z "$COMPOSE" ]]; then
    if command -v podman >/dev/null 2>&1; then
      COMPOSE="podman compose"
    else
      COMPOSE="docker compose"
    fi
  fi
  if $COMPOSE exec -T redis-master redis-cli -a panchang-dev PING 2>/dev/null | grep -qi pong; then
    $COMPOSE exec -T redis-master redis-cli -a panchang-dev --scan --pattern "$pattern" 2>/dev/null | wc -l | tr -d ' '
    return 0
  fi
  return 1
}

verify_cluster_fallback() {
  echo "warning: Redis SCAN N/A (cluster or unreachable); timing re-GET of one warmed month" >&2
  local year="$Y"
  local month
  month="$(date -u +%m)"
  month=$((10#$month))
  local start end elapsed
  start=$(date +%s)
  api_connect "/panchang.v1.PanchangService/GetFestivalsMonth" \
    "{\"location\":{\"lat\":${first_lat},\"lon\":${first_lon},\"tz\":\"${first_tz}\"},\"year\":${year},\"month\":${month}}" >/dev/null
  end=$(date +%s)
  elapsed=$((end - start))
  if [[ "$elapsed" -gt 5 ]]; then
    echo "re-GET took ${elapsed}s (>5s); cache may not be warm" >&2
    exit 1
  fi
  echo "cluster fallback ok (${elapsed}s)"
}

echo "verifying Redis population (cities=${n_cities} min_keys=${MIN_KEYS})..."
if count="$(count_keys_cli)"; then
  echo "panchang:daily:v2:* keys=${count} (min ${MIN_KEYS})"
  if [[ "$count" -lt "$MIN_KEYS" ]]; then
    echo "Redis key count ${count} < ${MIN_KEYS}" >&2
    exit 1
  fi
elif [[ -n "$REDIS_CLUSTER_ADDRS" ]]; then
  verify_cluster_fallback
else
  echo "could not SCAN Redis (set REDIS_URL with reachable host, or run with compose redis-master up)" >&2
  exit 1
fi

echo "cache-warm ok (${n_cities} cities)"
