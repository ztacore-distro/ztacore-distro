#!/usr/bin/env bash
# Verify that the FIPS 140-3 build linked the expected Go Cryptographic Module.
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
cd "$ROOT_DIR"

FIPS_MODULE_VERSION="${FIPS_MODULE_VERSION:-v1.26.0}"
MIN_GO_VERSION="${FIPS_MIN_GO_VERSION:-1.26.12}"
EXPECTED_SETTING="GOFIPS140=${FIPS_MODULE_VERSION}"

fail() {
  echo "verify-fips: FAIL: $*" >&2
  exit 1
}

# 1. Toolchain floor: module v1.26.0 is only complete from Go 1.26.12.
go_version=$(go env GOVERSION)
toolchain=${go_version#go}
toolchain=${toolchain%%-*}
oldest=$(printf '%s\n%s\n' "$MIN_GO_VERSION" "$toolchain" | sort -V | head -1)
[[ "$oldest" == "$MIN_GO_VERSION" ]] ||
  fail "Go $go_version is older than required $MIN_GO_VERSION; FIPS module $FIPS_MODULE_VERSION needs a newer toolchain"

# 2. Build the probe against the pinned module.
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
GOFIPS140="$FIPS_MODULE_VERSION" go build -o "$tmp/fips-probe" "$ROOT_DIR/scripts/fips-probe/main.go" ||
  fail "could not build FIPS probe with $EXPECTED_SETTING"

# 3. Build settings must record the pinned module.
go version -m "$tmp/fips-probe" | grep -qF "$EXPECTED_SETTING" ||
  fail "FIPS probe build settings lack $EXPECTED_SETTING"

# 4. The probe must report FIPS mode active with the exact module version.
actual=$("$tmp/fips-probe")
expected="enabled=true version=$FIPS_MODULE_VERSION"
[[ "$actual" == "$expected" ]] || fail "FIPS probe reported '$actual', expected '$expected'"

# 5. Every shipped FIPS binary must carry the same build setting.
for bin in "$ROOT_DIR/bin/fips/ztactl" "$ROOT_DIR"/operators/*/bin/fips/manager; do
  rel=${bin#"$ROOT_DIR"/}
  [[ -f "$bin" ]] || fail "missing FIPS binary: $rel"
  go version -m "$bin" | grep -qF "$EXPECTED_SETTING" ||
    fail "$rel lacks $EXPECTED_SETTING in its build settings"
done

# 6. Negative control: the standard build must remain unfrozen.
std="$ROOT_DIR/bin/ztactl"
if [ ! -f "$std" ]; then
  # Clean-tree baseline: the standard binary is what the negative control
  # checks, so build it (standard linkage, GOFIPS140 unset) when the gate
  # runs on a tree without one.
  echo "verify-fips: building standard binary $std for the negative control" >&2
  mkdir -p "$ROOT_DIR/bin"
  (cd "$ROOT_DIR/cli/ztactl/cmd/ztactl" && env -u GOFIPS140 go build -o "$std" .) ||
    fail "could not build standard binary $std"
fi
[[ -f "$std" ]] || fail "missing standard binary: bin/ztactl"
if go version -m "$std" | grep -q 'GOFIPS140'; then
  fail "standard binary bin/ztactl was linked with a FIPS module"
fi

echo "verify-fips: OK (module $FIPS_MODULE_VERSION, toolchain $go_version)"
