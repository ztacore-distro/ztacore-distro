#!/usr/bin/env bash
set -euo pipefail

SCRIPT_PATH="${BASH_SOURCE[0]:-$0}"
ROOT_DIR=$(cd "$(dirname "$SCRIPT_PATH")/.." && pwd -P)
DISCLAIMER="This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."

root="$ROOT_DIR"
output=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --root)
      root="$2"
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

if [[ -z "$output" ]]; then
  echo "--output is required" >&2
  exit 2
fi

python3 - "$root" "$output" "$DISCLAIMER" <<'PY'
import json
import re
import sys
from pathlib import Path

root, output, disclaimer = sys.argv[1:4]
components = [
    ("ztactl", "cli/ztactl/Dockerfile.distroless"),
    ("classification-labeler", "operators/classification-labeler/Dockerfile.distroless"),
    ("policy-evidence-collector", "operators/policy-evidence-collector/Dockerfile.distroless"),
    ("spire-trust-bundle-sync", "operators/spire-trust-bundle-sync/Dockerfile.distroless"),
]
forbidden = ("GOEXPERIMENT=boringcrypto", "-tags=boringcrypto", "GODEBUG=fips140=")
expected_base = "gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5"
expected_crypto = "ARG GOFIPS140=off; no forbidden Go crypto settings"
expected_claim = "this base makes no system-FIPS claim"

checks = []


def add(component, suffix, expected, observed, status):
    checks.append({
        "id": f"{component}-distroless.distroless.{suffix}",
        "component": f"{component}-distroless",
        "level": "L1",
        "expected": expected,
        "observed": observed,
        "status": status,
    })


for component, relative in components:
    path = Path(root) / relative
    if not path.is_file():
        fallback = Path(root) / "Dockerfile.distroless"
        if fallback.is_file():
            path = fallback

    if not path.is_file():
        observed = f"missing: {relative}"
        add(component, "base", expected_base, observed, "fail")
        add(component, "crypto-args", expected_crypto, observed, "fail")
        add(component, "no-system-fips-claim", expected_claim, observed, "fail")
        continue

    text = path.read_text()
    from_lines = [line for line in text.splitlines() if line.strip().upper().startswith("FROM ")]
    runtime_ref = ""
    if from_lines:
        parts = from_lines[-1].strip().split()
        if len(parts) >= 2:
            runtime_ref = parts[1]

    add(component, "base", expected_base, runtime_ref or "no runtime FROM", "pass" if runtime_ref == expected_base else "fail")

    found_forbidden = [token for token in forbidden if token in text]
    arg_match = re.search(r"^ARG GOFIPS140=(\S+)", text, re.MULTILINE)
    if found_forbidden:
        crypto_observed = found_forbidden[0]
    elif arg_match:
        crypto_observed = f"ARG GOFIPS140={arg_match.group(1)}; no forbidden Go crypto settings"
    else:
        crypto_observed = "missing ARG GOFIPS140="
    crypto_status = "pass" if arg_match and not found_forbidden else "fail"
    add(component, "crypto-args", expected_crypto, crypto_observed, crypto_status)

    claim_status = "pass" if expected_claim in text else "fail"
    add(component, "no-system-fips-claim", expected_claim, expected_claim if claim_status == "pass" else "missing comment", claim_status)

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
