#!/usr/bin/env bash
set -euo pipefail

SCRIPT_PATH="${BASH_SOURCE[0]:-$0}"
ROOT_DIR=$(cd "$(dirname "$SCRIPT_PATH")/.." && pwd -P)
DISCLAIMER="This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."

binary=""
manifest=""
output=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --binary)
      binary="$2"
      shift 2
      ;;
    --manifest)
      manifest="$2"
      shift 2
      ;;
    --output)
      output="$2"
      shift 2
      ;;
    *)
      echo "unknown argument: $1" >&2
      exit 2
      ;;
  esac
done

if [[ -z "$binary" || -z "$manifest" || -z "$output" ]]; then
  echo "--binary, --manifest, and --output are required" >&2
  exit 2
fi

binary_sha=""
if [[ -f "$binary" ]]; then
  binary_sha=$(sha256sum "$binary" | cut -d' ' -f1)
fi

python3 - "$manifest" "$output" "$DISCLAIMER" "$binary_sha" <<'PY'
import json
import re
import sys
from pathlib import Path

manifest, output, disclaimer, binary_sha = sys.argv[1:5]
component = "cedar-evaluator"
reason = "No vendor attestation for the aws-lc-rs FIPS module; runtime capability not claimed."

checks = []


def add(suffix, expected, observed, status, **extra):
    check = {
        "id": f"{component}.{suffix}",
        "component": component,
        "level": "L1",
        "expected": expected,
        "observed": observed,
        "status": status,
    }
    check.update(extra)
    checks.append(check)


try:
    text = Path(manifest).read_text()
    fips_features = re.compile(r'features\s*=\s*\[[^\]]*"fips"[^\]]*\]')
    fips_lines = [
        line.strip()
        for line in text.splitlines()
        if "aws-lc-rs" in line and fips_features.search(line)
    ]
    observed_feature = fips_lines[0] if fips_lines else 'aws-lc-rs line without "fips" in features'
    feature_status = "pass" if fips_lines else "fail"
except OSError as exc:
    observed_feature = f"missing manifest: {exc}"
    feature_status = "fail"

add("build.fips-feature", 'aws-lc-rs dependency with "fips" in its features list', observed_feature, feature_status)

sha_status = "pass" if re.match(r"^[0-9a-f]{64}$", binary_sha) else "fail"
add("build.binary-sha256", "sha256 of the evaluator binary", binary_sha or "binary not found", sha_status)

add(
    "fips-capability",
    "vetted vendor FIPS validation of the aws-lc-rs module",
    None,
    "unknown",
    reason=reason,
)

statuses = ("pass", "fail", "unknown", "not_observed", "not_applicable")
summary = {status: sum(1 for check in checks if check["status"] == status) for status in statuses}
report = {
    "schemaVersion": 1,
    "disclaimer": disclaimer,
    "checks": checks,
    "summary": summary,
}

output_path = Path(output)
output_path.parent.mkdir(parents=True, exist_ok=True)
output_path.write_text(json.dumps(report, indent=2) + "\n")
sys.exit(1 if summary["fail"] else 0)
PY
