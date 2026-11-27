#!/usr/bin/env bash
set -euo pipefail

SCRIPT_PATH="${BASH_SOURCE[0]:-$0}"
ROOT_DIR=$(cd "$(dirname "$SCRIPT_PATH")/.." && pwd -P)

tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT

assert_eq() { [[ "$2" == "$3" ]] || { echo "FAIL: $1: expected '$3', got '$2'" >&2; exit 1; }; }

test_real_manifest_passes() {
  local out="$tmpdir/real.json"
  bash "$ROOT_DIR/scripts/fips-cedar-report.sh" \
    --binary /bin/true \
    --manifest "$ROOT_DIR/cedar-evaluator/Cargo.toml" \
    --output "$out"
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); c={x["id"]:x for x in d["checks"]}; assert c["cedar-evaluator.build.fips-feature"]["status"]=="pass"; assert c["cedar-evaluator.fips-capability"]["status"]=="unknown"; assert d["disclaimer"]=="This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."' "$out"
  local expected
  expected=$(sha256sum /bin/true | cut -d' ' -f1)
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); c={x["id"]:x for x in d["checks"]}; assert c["cedar-evaluator.build.binary-sha256"]["observed"]==sys.argv[2]' "$out" "$expected"
}

test_manifest_without_fips_feature_fails() {
  cat > "$tmpdir/no-fips.toml" <<'EOF'
[package]
name = "cedar-evaluator"
version = "0.1.0"
edition = "2021"

[dependencies]
cedar-policy = "=4.15.0"
aws-lc-rs = { version = "=1.19.0", default-features = false }
serde_json = "1"
EOF
  local out="$tmpdir/no-fips.json"
  if bash "$ROOT_DIR/scripts/fips-cedar-report.sh" \
    --binary /bin/true \
    --manifest "$tmpdir/no-fips.toml" \
    --output "$out"; then
    echo "FAIL: manifest without FIPS feature was accepted" >&2
    exit 1
  fi
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); c={x["id"]:x["status"] for x in d["checks"]}; assert c["cedar-evaluator.build.fips-feature"]=="fail"; assert c["cedar-evaluator.fips-capability"]=="unknown"' "$out"
}

test_real_manifest_passes
test_manifest_without_fips_feature_fails

echo "fips-cedar-report test: PASS"
