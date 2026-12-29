#!/usr/bin/env bash
# Clone Swiss Ephemeris (AGPL), build libswe.a, and ensure ephemeris files exist.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEST="${ROOT}/third_party/swisseph"
EPHE="${DEST}/ephe"
REPO_URL="${SWISSEPH_REPO:-https://github.com/aloistr/swisseph.git}"
USAGE_README="${ROOT}/third_party/swisseph.README.md"

mkdir -p "${ROOT}/third_party"

# Keep a copy of our usage README outside the clone tree.
if [[ -f "${DEST}/README.md" ]] && grep -q "One-shot setup" "${DEST}/README.md" 2>/dev/null; then
  cp "${DEST}/README.md" "${USAGE_README}"
fi

if [[ ! -f "${DEST}/swephexp.h" ]]; then
  echo "Cloning Swiss Ephemeris into ${DEST}…"
  TMP="$(mktemp -d)"
  git clone --depth 1 "${REPO_URL}" "${TMP}/swisseph"
  rm -rf "${DEST}"
  mv "${TMP}/swisseph" "${DEST}"
  rm -rf "${TMP}"
fi

if [[ -f "${USAGE_README}" ]]; then
  cp "${USAGE_README}" "${DEST}/README.md"
fi

echo "Building libswe.a…"
# Rebuild objects so -DTLSOFF is applied even when a previous Linux build used TLS.
# The Go adapter already serializes Swiss calls with a process-wide mutex.
rm -f "${DEST}"/*.o "${DEST}/libswe.a"
make -C "${DEST}" libswe.a CFLAGS="-g -Wall -fPIC -DTLSOFF"

mkdir -p "${EPHE}"
if [[ ! -f "${EPHE}/sepl_18.se1" ]]; then
  echo "WARN: ${EPHE}/sepl_18.se1 missing; clone should include ephe/ — check checkout." >&2
fi

cat <<EOF

Swiss Ephemeris ready.
  SE_EPHE_PATH=${EPHE}
  CGO_ENABLED=1 go test -tags swiss ./...
  CGO_ENABLED=1 SE_EPHE_PATH=${EPHE} go run -tags swiss ./cmd/api
EOF
