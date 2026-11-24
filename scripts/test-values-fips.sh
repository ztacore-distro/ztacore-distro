#!/usr/bin/env bash
set -euo pipefail

SCRIPT_PATH="${BASH_SOURCE[0]:-$0}"
ROOT_DIR=$(cd "$(dirname "$SCRIPT_PATH")/.." && pwd -P)
CHART_DIR="$ROOT_DIR/charts/ztacore"

if ! command -v helm >/dev/null 2>&1; then
  echo "test-values-fips: SKIP (helm not available)" >&2
  exit 0
fi

tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT

# Default values: no FIPS-tagged owned images
helm template ztacore "$CHART_DIR" > "$tmpdir/default.txt" 2>&1 || true
if grep -qF 'classification-labeler:fips' "$tmpdir/default.txt"; then
  echo "test-values-fips: FAIL (default values contains classification-labeler:fips)" >&2
  exit 1
fi

# FIPS overlay: owned images use :fips tag
helm template ztacore "$CHART_DIR" -f "$CHART_DIR/values-fips.yaml" > "$tmpdir/overlay.txt" 2>&1 || true
for tag in "classification-labeler:fips" "spire-trust-bundle-sync:fips" "policy-evidence-collector:fips"; do
  if ! grep -qF "$tag" "$tmpdir/overlay.txt"; then
    echo "test-values-fips: FAIL (overlay missing $tag)" >&2
    exit 1
  fi
done

echo "test-values-fips: PASS"
