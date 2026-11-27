#!/usr/bin/env bash
set -euo pipefail

SCRIPT_PATH="${BASH_SOURCE[0]:-$0}"
ROOT_DIR=$(cd "$(dirname "$SCRIPT_PATH")/.." && pwd -P)

tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT

test_real_distroless_files_pass() {
  local out="$tmpdir/real.json"
  bash "$ROOT_DIR/scripts/fips-distroless-check.sh" --root "$ROOT_DIR" --output "$out"
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert len(d["checks"])==12 and all(c["status"]=="pass" for c in d["checks"])' "$out"
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert d["disclaimer"]=="This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."' "$out"
}

test_unpinned_distroless_base_fails() {
  mkdir -p "$tmpdir/bad1"
  cat > "$tmpdir/bad1/Dockerfile.distroless" <<'EOF'
FROM golang:1.26-alpine AS builder
ARG GOFIPS140=off
FROM gcr.io/distroless/static-debian13:nonroot
EOF
  if bash "$ROOT_DIR/scripts/fips-distroless-check.sh" --root "$tmpdir/bad1" --output "$tmpdir/bad1.json"; then
    echo "FAIL: unpinned distroless base was accepted" >&2
    exit 1
  fi
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert any(c["id"].endswith(".distroless.base") and c["status"]=="fail" for c in d["checks"])' "$tmpdir/bad1.json"
}

test_ubi_distroless_base_fails() {
  mkdir -p "$tmpdir/bad2"
  cat > "$tmpdir/bad2/Dockerfile.distroless" <<'EOF'
FROM golang:1.26-alpine AS builder
ARG GOFIPS140=off
FROM registry.access.redhat.com/ubi9/ubi-micro:latest@sha256:dbd325b96bcd432dd42816d31412bdf1dc0fb973b79ed310344bc23c76c068db
EOF
  if bash "$ROOT_DIR/scripts/fips-distroless-check.sh" --root "$tmpdir/bad2" --output "$tmpdir/bad2.json"; then
    echo "FAIL: UBI base in distroless variant was accepted" >&2
    exit 1
  fi
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert any(c["id"].endswith(".distroless.base") and c["status"]=="fail" for c in d["checks"])' "$tmpdir/bad2.json"
}

test_godebug_setting_fails() {
  mkdir -p "$tmpdir/bad3"
  cat > "$tmpdir/bad3/Dockerfile.distroless" <<'EOF'
FROM golang:1.26-alpine AS builder
ARG GOFIPS140=off
ENV GODEBUG=fips140=on
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
EOF
  if bash "$ROOT_DIR/scripts/fips-distroless-check.sh" --root "$tmpdir/bad3" --output "$tmpdir/bad3.json"; then
    echo "FAIL: forbidden GODEBUG setting was accepted" >&2
    exit 1
  fi
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert any(c["id"].endswith(".distroless.crypto-args") and c["status"]=="fail" for c in d["checks"])' "$tmpdir/bad3.json"
}

test_default_dockerfiles_stay_distroless_free() {
  for dockerfile in \
    "$ROOT_DIR/cli/ztactl/Dockerfile" \
    "$ROOT_DIR/operators/classification-labeler/Dockerfile" \
    "$ROOT_DIR/operators/policy-evidence-collector/Dockerfile" \
    "$ROOT_DIR/operators/spire-trust-bundle-sync/Dockerfile"; do
    if grep -qF 'gcr.io/distroless/' "$dockerfile"; then
      echo "FAIL: default Dockerfile contains distroless base: $dockerfile" >&2
      exit 1
    fi
  done
}

test_real_distroless_files_pass
test_unpinned_distroless_base_fails
test_ubi_distroless_base_fails
test_godebug_setting_fails
test_default_dockerfiles_stay_distroless_free

echo "fips-distroless-check test: PASS"
