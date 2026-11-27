#!/usr/bin/env bash
set -euo pipefail

SCRIPT_PATH="${BASH_SOURCE[0]:-$0}"
ROOT_DIR=$(cd "$(dirname "$SCRIPT_PATH")/.." && pwd -P)

tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT

assert_eq() { [[ "$2" == "$3" ]] || { echo "FAIL: $1: expected '$3', got '$2'" >&2; exit 1; }; }

test_real_dockerfiles_pass() {
  local out="$tmpdir/real.json"
  bash "$ROOT_DIR/scripts/fips-image-base-check.sh" --root "$ROOT_DIR" --output "$out"
  local n
  n=$(python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); print(len([c for c in d["checks"] if c["status"]=="pass"]))' "$out")
  assert_eq "all checks pass" "$n" "12"
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert d["disclaimer"]=="This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."' "$out"
}

test_non_ubi_base_fails() {
  mkdir -p "$tmpdir/bad1"
  cat > "$tmpdir/bad1/Dockerfile" <<'EOF'
FROM golang:1.26-alpine AS builder
ARG GOFIPS140=off
FROM alpine:3.20@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
EOF
  if bash "$ROOT_DIR/scripts/fips-image-base-check.sh" --root "$tmpdir/bad1" --output "$tmpdir/bad1.json"; then
    echo "FAIL: non-UBI runtime base was accepted" >&2
    exit 1
  fi
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert any(c["id"].endswith(".base.registry") and c["status"]=="fail" for c in d["checks"])' "$tmpdir/bad1.json"
}

test_unpinned_base_fails() {
  mkdir -p "$tmpdir/bad2"
  cat > "$tmpdir/bad2/Dockerfile" <<'EOF'
FROM golang:1.26-alpine AS builder
ARG GOFIPS140=off
FROM registry.access.redhat.com/ubi9/ubi-micro:latest
EOF
  if bash "$ROOT_DIR/scripts/fips-image-base-check.sh" --root "$tmpdir/bad2" --output "$tmpdir/bad2.json"; then
    echo "FAIL: unpinned runtime base was accepted" >&2
    exit 1
  fi
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert any(c["id"].endswith(".base.digest") and c["status"]=="fail" for c in d["checks"])' "$tmpdir/bad2.json"
}

test_forbidden_settings_fail() {
  mkdir -p "$tmpdir/bad3"
  cat > "$tmpdir/bad3/Dockerfile" <<'EOF'
FROM golang:1.26-alpine AS builder
ARG GOFIPS140=off
ENV GOEXPERIMENT=boringcrypto
FROM registry.access.redhat.com/ubi9/ubi-micro:latest@sha256:dbd325b96bcd432dd42816d31412bdf1dc0fb973b79ed310344bc23c76c068db
EOF
  if bash "$ROOT_DIR/scripts/fips-image-base-check.sh" --root "$tmpdir/bad3" --output "$tmpdir/bad3.json"; then
    echo "FAIL: forbidden crypto setting was accepted" >&2
    exit 1
  fi
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert any(c["id"].endswith(".build.crypto-args") and c["status"]=="fail" for c in d["checks"])' "$tmpdir/bad3.json"
}

test_no_forbidden_crypto_settings_in_executable_files() {
  ! git -C "$ROOT_DIR" grep -n -E 'GOEXPERIMENT=boringcrypto|-tags=boringcrypto|GODEBUG=fips140=(on|only)' -- Makefile .github/workflows/ci.yaml ':(glob)**/Dockerfile*' scripts \
    ':(exclude)scripts/fips-image-base-check.sh' ':(exclude)scripts/test-fips-image-base-check.sh' \
    ':(exclude)scripts/fips-distroless-check.sh' ':(exclude)scripts/test-fips-distroless-check.sh' \
    ':(exclude)scripts/fips-doc-claim-check.py' ':(exclude)scripts/test-fips-doc-claim-check.py'
}

test_ci_wires_all_fips_reports() {
  for needle in \
    'fips-image-base-check.sh --root . --output dist/fips-image-base-check.json' \
    'fips-distroless-check.sh --root . --output dist/fips-distroless-check.json' \
    'fips-cedar-report.sh --binary dist/cedar-evaluator --manifest cedar-evaluator/Cargo.toml --output dist/fips-cedar-report.json' \
    '--runtime-report dist/fips-image-base-check.json' \
    '--runtime-report dist/fips-distroless-check.json' \
    '--runtime-report dist/fips-cedar-report.json' \
    '--config-values charts/ztacore/values.yaml --provenance config/fips-upstream-provenance.json'; do
    grep -qF -- "$needle" "$ROOT_DIR/.github/workflows/ci.yaml" || { echo "FAIL: CI missing: $needle" >&2; exit 1; }
  done
}

test_real_dockerfiles_pass
test_non_ubi_base_fails
test_unpinned_base_fails
test_forbidden_settings_fail
test_no_forbidden_crypto_settings_in_executable_files
test_ci_wires_all_fips_reports

echo "fips-image-base-check test: PASS"
