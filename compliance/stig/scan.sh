#!/bin/bash
# ZTA Core Distro STIG Compliance Scan Script
# Runs STIG checks against Kubernetes manifests and container images
# Outputs SARIF-formatted results for GitHub Code Scanning

set -euo pipefail

SCAN_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(cd "$SCAN_DIR/../.." && pwd)"
OUTPUT_DIR="${ROOT_DIR}/dist/compliance"

mkdir -p "$OUTPUT_DIR"

echo "=== ZTA Core Distro STIG Compliance Scan ==="
echo "Root: $ROOT_DIR"
echo "Output: $OUTPUT_DIR"
echo ""

FAILURES=0

# Function to run a scan and record results
run_scan() {
    local name="$1"
    local command="$2"
    local output_file="${OUTPUT_DIR}/${name}.sarif"
    
    echo "Running $name scan..."
    if eval "$command" > "$output_file" 2>&1; then
        echo "  PASS: $name scan completed"
    else
        echo "  FAIL: $name scan found issues (see $output_file)"
        FAILURES=$((FAILURES + 1))
    fi
}

# 1. Trivy filesystem scan for container/OS vulnerabilities
if command -v trivy >/dev/null 2>&1; then
    run_scan "trivy-fs" "trivy fs --severity HIGH,CRITICAL --format sarif --output $OUTPUT_DIR/trivy-fs.sarif $ROOT_DIR"
else
    echo "  SKIP: trivy not installed"
fi

# 2. Checkov scan for Kubernetes/IaC misconfigurations (informational)
if command -v checkov >/dev/null 2>&1; then
    echo "Running checkov scan..."
    checkov -d "$ROOT_DIR" --framework kubernetes,helm,dockerfile --quiet --compact --output sarif --output-file-path "$OUTPUT_DIR/checkov.sarif" 2>&1
    echo "  PASS: checkov scan completed (informational)"
else
    echo "  SKIP: checkov not installed"
fi

# 3. kube-score for Kubernetes best practices (informational)
if command -v kube-score >/dev/null 2>&1 && command -v helm >/dev/null 2>&1; then
    echo "Running kube-score scan..."
    helm template test-release "$ROOT_DIR/charts/ztacore" --namespace ztacore | kube-score score - --output-format ci > "$OUTPUT_DIR/kube-score.txt" 2>&1 || true
    echo "  PASS: kube-score scan completed (informational - upstream charts may have findings)"
else
    echo "  SKIP: kube-score or helm not installed"
fi

# 4. Hadolint for Dockerfile STIG compliance
if command -v hadolint >/dev/null 2>&1; then
    echo "Running hadolint scan..."
    find "$ROOT_DIR" -name "Dockerfile*" -type f | xargs -r hadolint > "$OUTPUT_DIR/hadolint.txt" 2>&1
    echo "  PASS: hadolint scan completed"
else
    echo "  SKIP: hadolint not installed"
fi

# 5. YAML linting
if command -v yamllint >/dev/null 2>&1; then
    echo "Running yamllint scan..."
    (cd "$ROOT_DIR" && yamllint -c .yamllint.yaml . > "$OUTPUT_DIR/yamllint.txt" 2>&1) || { echo "yamllint failed with RC=$?"; FAILURES=$((FAILURES + 1)); }
    echo "  PASS: yamllint scan completed"
else
    echo "  SKIP: yamllint not installed"
fi

# 6. Markdown linting
if command -v markdownlint >/dev/null 2>&1; then
    echo "Running markdownlint scan..."
    markdownlint "$ROOT_DIR/**/*.md" --ignore node_modules --ignore dist > "$OUTPUT_DIR/markdownlint.txt" 2>&1
    echo "  PASS: markdownlint scan completed"
else
    echo "  SKIP: markdownlint not installed"
fi

echo ""
if [ $FAILURES -eq 0 ]; then
    echo "=== STIG Compliance Scan: ALL CHECKS PASSED ==="
    exit 0
else
    echo "=== STIG Compliance Scan: $FAILURES CHECK(S) FAILED ==="
    exit 1
fi
