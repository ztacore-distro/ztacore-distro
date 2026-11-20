#!/bin/bash
# Demo validation test for ZTA Core Distro
# Validates demo files exist

set -euo pipefail

DEMO_DIR="demo"
FAIL=0

echo "=== ZTA Core Distro Demo Validation ==="

# Test: demo/Makefile exists
if [ ! -f "$DEMO_DIR/Makefile" ]; then
    echo "FAIL: demo/Makefile not found"
    FAIL=1
else
    echo "PASS: demo/Makefile found"
fi

# Test: demo/kind-config.yaml exists
if [ ! -f "$DEMO_DIR/kind-config.yaml" ]; then
    echo "FAIL: demo/kind-config.yaml not found"
    FAIL=1
else
    echo "PASS: demo/kind-config.yaml found"
fi

# Test: demo/workloads/ directory exists
if [ ! -d "$DEMO_DIR/workloads" ]; then
    echo "FAIL: demo/workloads directory not found"
    FAIL=1
else
    echo "PASS: demo/workloads directory found"
fi

# Test: demo/scripts/ directory exists
if [ ! -d "$DEMO_DIR/scripts" ]; then
    echo "FAIL: demo/scripts directory not found"
    FAIL=1
else
    echo "PASS: demo/scripts directory found"
fi

if [ $FAIL -eq 0 ]; then
    echo ""
    echo "=== All demo validation checks PASSED ==="
    exit 0
else
    echo ""
    echo "=== Some checks FAILED ==="
    exit 1
fi
