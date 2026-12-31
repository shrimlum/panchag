#!/usr/bin/env bash
# Clone Swiss Ephemeris (AGPL), build libswe.a, and ensure ephemeris files exist.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEST="${ROOT}/third_party/swisseph"
EPHE="${DEST}/ephe"
REPO_URL="${SWISSEPH_REPO:-https://github.com/aloistr/swisseph.git}"
# v2.10.3bfinal — pin so CI cache and the production image use the same Swiss revision.
SWISSEPH_REV="${SWISSEPH_REV:-f4dcd18e8005dde95fd8a8d2312ed12f9accd1b0}"
USAGE_README="${ROOT}/third_party/swisseph.README.md"

mkdir -p "${ROOT}/third_party"

# Keep our usage README; never replace it with the upstream Swiss README.
if [[ ! -f "${USAGE_README}" ]] && [[ -f "${DEST}/README.md" ]] && grep -q "One-shot setup" "${DEST}/README.md" 2>/dev/null; then
  cp "${DEST}/README.md" "${USAGE_README}"
fi

need_clone=0
if [[ ! -f "${DEST}/swephexp.h" ]]; then
  need_clone=1
elif [[ ! -d "${DEST}/.git" ]] || [[ "$(git -C "${DEST}" rev-parse HEAD 2>/dev/null || true)" != "${SWISSEPH_REV}" ]]; then
  need_clone=1
fi

if [[ "${need_clone}" -eq 1 ]]; then
  echo "Cloning Swiss Ephemeris ${SWISSEPH_REV} into ${DEST}…"
  TMP="$(mktemp -d)"
  git clone --depth 1 "${REPO_URL}" "${TMP}/swisseph"
  git -C "${TMP}/swisseph" fetch --depth 1 origin "${SWISSEPH_REV}"
  git -C "${TMP}/swisseph" checkout --detach "${SWISSEPH_REV}"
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
  echo "ERROR: ${EPHE}/sepl_18.se1 missing; Swiss Ephemeris data files are required." >&2
  exit 1
fi

cat <<EOF

Swiss Ephemeris ready.
  SE_EPHE_PATH=${EPHE}
  CGO_ENABLED=1 go test -tags swiss ./...
  CGO_ENABLED=1 SE_EPHE_PATH=${EPHE} go run -tags swiss ./cmd/api
EOF
