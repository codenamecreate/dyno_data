#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "usage: $0 <version> <checksums.txt> <output-dir>" >&2
  exit 1
}

[[ $# -ge 3 ]] || usage

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${1#v}"
CHECKSUMS_FILE="$2"
OUTPUT_DIR="$3"

WINDOWS_AMD64_SHA256="$(awk '$2 ~ /windows_amd64/ { print $1; exit }' "$CHECKSUMS_FILE")"
if [[ -z "$WINDOWS_AMD64_SHA256" ]]; then
  echo "error: windows_amd64 checksum not found in $CHECKSUMS_FILE" >&2
  exit 1
fi

MANIFEST_ROOT="$OUTPUT_DIR/manifests/c/CodenameCreate/DynoData/${VERSION}"
mkdir -p "$MANIFEST_ROOT"

render() {
  local tmpl="$1"
  local out="$2"
  sed \
    -e "s/{{VERSION}}/${VERSION}/g" \
    -e "s/{{WINDOWS_AMD64_SHA256}}/${WINDOWS_AMD64_SHA256}/g" \
    "$tmpl" >"$out"
}

render "$ROOT/packaging/winget/CodenameCreate.DynoData.installer.yaml.tmpl" \
  "$MANIFEST_ROOT/CodenameCreate.DynoData.installer.yaml"
render "$ROOT/packaging/winget/CodenameCreate.DynoData.locale.en-US.yaml.tmpl" \
  "$MANIFEST_ROOT/CodenameCreate.DynoData.locale.en-US.yaml"
render "$ROOT/packaging/winget/CodenameCreate.DynoData.yaml.tmpl" \
  "$MANIFEST_ROOT/CodenameCreate.DynoData.yaml"

echo "wrote winget manifests under $MANIFEST_ROOT"