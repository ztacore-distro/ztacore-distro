#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="spire"
OUTPUT="dist/fips-spire-svid-probe.json"

usage() {
  cat <<'USAGE'
usage: fips-spire-svid-probe.sh [--namespace ns] [--output file] [--help]

Best-effort read-only probe for the SPIRE agent workload API socket.
Emits one L2 check with status: pass|fail|unknown|not_observed|not_applicable.
Unobservable sockets (no pod, RBAC denial, kubectl absent) are not_observed.
USAGE
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --namespace) NAMESPACE="$2"; shift 2 ;;
    --output) OUTPUT="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown arg: $1" >&2; usage >&2; exit 2 ;;
  esac
done

mkdir -p "$(dirname "$OUTPUT")"

export FIPS_SPIRE_NAMESPACE="$NAMESPACE"
export FIPS_SPIRE_OUTPUT="$OUTPUT"

python3 - <<'PY'
import datetime
import json
import os
import subprocess

ns = os.environ["FIPS_SPIRE_NAMESPACE"]
out = os.environ["FIPS_SPIRE_OUTPUT"]
check = {
    "id": "spire-agent.workload-api.socket",
    "component": "spire-agent",
    "level": "L2",
    "expected": f"socket /run/spire/sockets/agent.sock in spire-agent pod (namespace {ns})",
    "observed": "pod not found",
    "status": "not_observed",
    "reason": "spire-agent pod not found",
}

pod = ""
try:
    listing = subprocess.run(
        ["kubectl", "get", "pods", "-n", ns, "-o", "name"],
        capture_output=True, text=True, timeout=15,
    )
except (OSError, subprocess.SubprocessError):
    check["observed"] = "kubectl unavailable"
    check["reason"] = "kubectl unavailable"
else:
    raw = [line.strip() for line in listing.stdout.splitlines() if line.strip()]
    for line in raw:
        name = line.split("/", 1)[1].split()[0] if line.startswith("pod/") else line.split()[0]
        if name.startswith("spire-agent-"):
            pod = name
            break

if pod:
    check["observed"] = f"pod found: {pod}"
    try:
        probe = subprocess.run(
            ["kubectl", "exec", "-n", ns, pod, "--", "test", "-S", "/run/spire/sockets/agent.sock"],
            capture_output=True, text=True, timeout=15,
        )
    except (OSError, subprocess.SubprocessError):
        check["status"] = "not_observed"
        check["reason"] = "kubectl unavailable"
    else:
        stderr = (probe.stderr or "").lower()
        denied = any(word in stderr for word in ("forbidden", "denied", "unauthorized"))
        if probe.returncode == 0:
            check["status"] = "pass"
            check["reason"] = f"agent.sock present in {pod}"
        elif denied:
            check["status"] = "not_observed"
            check["reason"] = "kubectl exec denied"
        else:
            check["status"] = "fail"
            check["reason"] = f"agent.sock missing in {pod}"

report = {
    "schemaVersion": 1,
    "generatedAt": datetime.datetime.now(datetime.timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z"),
    "checks": [check],
    "disclaimer": "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.",
}
with open(out, "w", encoding="utf-8") as f:
    json.dump(report, f, indent=2, sort_keys=True)
    f.write("\n")
print(f"fips-spire-svid-probe: wrote {out}")
PY
