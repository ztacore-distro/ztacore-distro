#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
CHART="$ROOT_DIR/charts/ztacore"

fail() { echo "test-values-fips: FAIL: $*" >&2; exit 1; }

if ! command -v helm >/dev/null 2>&1; then
  echo "test-values-fips: SKIP: helm not installed" >&2
  exit 0
fi

default_out=$(helm template ztacore "$CHART" 2>/dev/null)
fips_out=$(helm template ztacore "$CHART" -f "$CHART/values-fips.yaml" 2>/dev/null)

for img in classification-labeler spire-trust-bundle-sync policy-evidence-collector; do
  echo "$default_out" | grep -q "ghcr.io/ztacore-distro/${img}:fips" && fail "default render unexpectedly contains ${img}:fips"
  echo "$fips_out" | grep -q "ghcr.io/ztacore-distro/${img}:fips" || fail "fips render missing ${img}:fips"
done

echo "test-values-fips: OK"