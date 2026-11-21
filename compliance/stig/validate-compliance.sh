#!/bin/bash
# ZTA Core Distro STIG compliance scan validation test
# Validates STIG automation artifacts exist

set -euo pipefail

STIG_DIR="compliance/stig"
OSCAL_DIR="compliance/oscal"
FAIL=0

echo "=== ZTA Core Distro STIG Compliance Validation ==="

# Test: scan.sh exists
if [ ! -f "$STIG_DIR/scan.sh" ]; then
    echo "FAIL: compliance/stig/scan.sh not found"
    FAIL=1
else
    echo "PASS: compliance/stig/scan.sh found"
fi

# Test: kubernetes-v1r12 directory exists
if [ ! -d "$STIG_DIR/kubernetes-v1r12" ]; then
    echo "FAIL: compliance/stig/kubernetes-v1r12 directory not found"
    FAIL=1
else
    echo "PASS: compliance/stig/kubernetes-v1r12 directory found"
fi

# Test: container-v1r8 directory exists
if [ ! -d "$STIG_DIR/container-v1r8" ]; then
    echo "FAIL: compliance/stig/container-v1r8 directory not found"
    FAIL=1
else
    echo "PASS: compliance/stig/container-v1r8 directory found"
fi

# Test: OSCAL component-definition template exists
if [ ! -f "$OSCAL_DIR/component-definition-template.json" ]; then
    echo "FAIL: compliance/oscal/component-definition-template.json not found"
    FAIL=1
else
    echo "PASS: compliance/oscal/component-definition-template.json found"
fi

# Test: OSCAL SSP template exists
if [ ! -f "$OSCAL_DIR/ssp-template.md" ]; then
    echo "FAIL: compliance/oscal/ssp-template.md not found"
    FAIL=1
else
    echo "PASS: compliance/oscal/ssp-template.md found"
fi

# Test: NIST control mappings exist
if [ ! -f "$OSCAL_DIR/control-mappings/nist-800-53-rev5.yaml" ]; then
    echo "FAIL: compliance/oscal/control-mappings/nist-800-53-rev5.yaml not found"
    FAIL=1
else
    echo "PASS: compliance/oscal/control-mappings/nist-800-53-rev5.yaml found"
fi

# Test: DoD ZTA capabilities mapping exists
if [ ! -f "$OSCAL_DIR/control-mappings/dod-zta-capabilities.yaml" ]; then
    echo "FAIL: compliance/oscal/control-mappings/dod-zta-capabilities.yaml not found"
    FAIL=1
else
    echo "PASS: compliance/oscal/control-mappings/dod-zta-capabilities.yaml found"
fi

# Test: compliance CI workflow exists
if [ ! -f ".github/workflows/compliance.yaml" ]; then
    echo "FAIL: .github/workflows/compliance.yaml not found"
    FAIL=1
else
    echo "PASS: .github/workflows/compliance.yaml found"
fi

if [ $FAIL -eq 0 ]; then
    echo ""
    echo "=== All STIG compliance validation checks PASSED ==="
    exit 0
else
    echo ""
    echo "=== Some checks FAILED ==="
    exit 1
fi
