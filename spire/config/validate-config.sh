#!/bin/bash
# spire config validation test
# Validates SPIRE server/agent configuration files exist and are parseable

set -euo pipefail

CONFIG_DIR="spire/config"
FAIL=0

echo "=== SPIRE Configuration Validation ==="

# Test: server.conf exists
if [ ! -f "$CONFIG_DIR/server.conf" ]; then
    echo "FAIL: server.conf not found"
    FAIL=1
else
    echo "PASS: server.conf found"
fi

# Test: agent.conf exists
if [ ! -f "$CONFIG_DIR/agent.conf" ]; then
    echo "FAIL: agent.conf not found"
    FAIL=1
else
    echo "PASS: agent.conf found"
fi

# Test: trust domain set in server.conf
if ! grep -q 'trust_domain = "example.mil"' "$CONFIG_DIR/server.conf" 2>/dev/null; then
    echo "FAIL: trust_domain not set correctly in server.conf"
    FAIL=1
else
    echo "PASS: trust_domain set in server.conf"
fi

# Test: EC_P384 key type (FIPS-approved) in server.conf
if ! grep -q 'ca_key_type = "EC_P384"' "$CONFIG_DIR/server.conf" 2>/dev/null; then
    echo "FAIL: ca_key_type EC_P384 not found in server.conf"
    FAIL=1
else
    echo "PASS: ca_key_type EC_P384 found"
fi

# Test: federation endpoint configured
if ! grep -q 'bundle_endpoint_url' "$CONFIG_DIR/server.conf" 2>/dev/null; then
    echo "FAIL: bundle_endpoint_url not found in server.conf"
    FAIL=1
else
    echo "PASS: bundle_endpoint_url found"
fi

# Test: trust domain federation config exists
if [ ! -f "spire/trust-domain/federation.yaml" ]; then
    echo "FAIL: federation.yaml not found"
    FAIL=1
else
    echo "PASS: federation.yaml found"
fi

if [ $FAIL -eq 0 ]; then
    echo ""
    echo "=== All SPIRE configuration checks PASSED ==="
    exit 0
else
    echo ""
    echo "=== Some checks FAILED ==="
    exit 1
fi
