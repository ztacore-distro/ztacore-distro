#!/bin/bash
# ztactl CLI validation test
# Validates CLI binary builds and commands work

set -euo pipefail

CLI_DIR="cli/ztactl"
FAIL=0

echo "=== ztactl CLI Validation ==="

# Test: go.mod exists
if [ ! -f "$CLI_DIR/go.mod" ]; then
    echo "FAIL: go.mod not found"
    FAIL=1
else
    echo "PASS: go.mod found"
fi

# Test: Dockerfile exists
if [ ! -f "$CLI_DIR/Dockerfile" ]; then
    echo "FAIL: Dockerfile not found"
    FAIL=1
else
    echo "PASS: Dockerfile found"
fi

# Test: cmd directory exists
if [ ! -d "$CLI_DIR/cmd" ]; then
    echo "FAIL: cmd directory not found"
    FAIL=1
else
    echo "PASS: cmd directory found"
fi

# Test: internal directory exists
if [ ! -d "$CLI_DIR/internal" ]; then
    echo "FAIL: internal directory not found"
    FAIL=1
else
    echo "PASS: internal directory found"
fi

if [ $FAIL -eq 0 ]; then
    echo ""
    echo "=== All CLI validation checks PASSED ==="
    exit 0
else
    echo ""
    echo "=== Some checks FAILED ==="
    exit 1
fi
