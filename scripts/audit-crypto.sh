#!/usr/bin/env bash
# Fail if production Go code imports a non-FIPS-approved crypto primitive.
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
WEAK_IMPORT='"crypto/(md5|sha1|rc4|des)"'

hits=$(grep -rnE --include='*.go' --exclude='*_test.go' "$WEAK_IMPORT" \
  "$ROOT_DIR/operators" "$ROOT_DIR/cli" || true)

if [[ -n "$hits" ]]; then
  echo "audit-crypto: FAIL: non-FIPS crypto imports found:" >&2
  echo "$hits" | sed "s|$ROOT_DIR/||" >&2
  exit 1
fi

echo "audit-crypto: OK (no md5/sha1/rc4/des imports in production Go code)"
