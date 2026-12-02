#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "usage: $0 <version> <checksums.txt> [output.rb]" >&2
  exit 1
}

[[ $# -ge 2 ]] || usage

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${1#v}"
CHECKSUMS_FILE="$2"
OUTPUT="${3:-Formula/dyno_data.rb}"
TEMPLATE="${TEMPLATE:-$ROOT/packaging/homebrew/dyno_data.rb.tmpl}"

lookup_sha() {
  local pattern="$1"
  awk -v pat="$pattern" '$2 ~ pat { print $1; exit }' "$CHECKSUMS_FILE"
}

DARWIN_ARM64_SHA256="$(lookup_sha 'darwin_arm64')"
DARWIN_AMD64_SHA256="$(lookup_sha 'darwin_amd64')"
LINUX_ARM64_SHA256="$(lookup_sha 'linux_arm64')"
LINUX_AMD64_SHA256="$(lookup_sha 'linux_amd64')"

for name in DARWIN_ARM64_SHA256 DARWIN_AMD64_SHA256 LINUX_ARM64_SHA256 LINUX_AMD64_SHA256; do
  if [[ -z "${!name}" ]]; then
    echo "error: missing checksum for $name in $CHECKSUMS_FILE" >&2
    exit 1
  fi
done

mkdir -p "$(dirname "$OUTPUT")"
sed \
  -e "s/{{VERSION}}/${VERSION}/g" \
  -e "s/{{DARWIN_ARM64_SHA256}}/${DARWIN_ARM64_SHA256}/g" \
  -e "s/{{DARWIN_AMD64_SHA256}}/${DARWIN_AMD64_SHA256}/g" \
  -e "s/{{LINUX_ARM64_SHA256}}/${LINUX_ARM64_SHA256}/g" \
  -e "s/{{LINUX_AMD64_SHA256}}/${LINUX_AMD64_SHA256}/g" \
  "$TEMPLATE" >"$OUTPUT"