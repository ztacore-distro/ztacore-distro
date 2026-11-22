#!/usr/bin/env bash
# Emit a machine-readable report for FIPS-linked build artifacts.
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)
cd "$ROOT_DIR"

OUT="${1:-dist/fips-build-report.json}"
FIPS_MODULE_VERSION="${FIPS_MODULE_VERSION:-v1.26.0}"
EXPECTED_SETTING="GOFIPS140=${FIPS_MODULE_VERSION}"

mkdir -p "$(dirname "$OUT")"

mapfile -t bins < <(find bin/fips operators/*/bin/fips -type f 2>/dev/null | sort)
if [[ ${#bins[@]} -eq 0 ]]; then
  echo "fips-build-report: FAIL: no FIPS binaries found" >&2
  exit 1
fi

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

python3 - "$OUT" "$FIPS_MODULE_VERSION" "$EXPECTED_SETTING" "$ROOT_DIR" "${bins[@]}" <<'PY'
import datetime, hashlib, json, os, subprocess, sys

out, fips_version, expected, root, *bins = sys.argv[1:]
generated = datetime.datetime.now(datetime.timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")
git_sha = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()
go_version = subprocess.check_output(["go", "env", "GOVERSION"], cwd=root, text=True).strip()

binaries = []
for b in bins:
    path = os.path.join(root, b) if not os.path.isabs(b) else b
    rel = os.path.relpath(path, root)
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    settings = subprocess.check_output(["go", "version", "-m", path], cwd=root, text=True)
    gofips = ""
    for line in settings.splitlines():
        line = line.strip()
        if not line.startswith("build\tGOFIPS140="):
            continue
        parts = line.split("\t", 2)
        if len(parts) == 3 and parts[1] == "GOFIPS140":
            gofips = parts[2]
            break
        if len(parts) == 2 and parts[1].startswith("GOFIPS140="):
            gofips = parts[1].split("=", 1)[1]
            break
    if gofips != fips_version:
        raise SystemExit(f"fips-build-report: FAIL: {rel} has GOFIPS140={gofips!r}, expected {fips_version!r}")
    binaries.append({"path": rel, "sha256": h.hexdigest(), "goFips140": gofips})

report = {
    "schemaVersion": 1,
    "generatedAt": generated,
    "gitSha": git_sha,
    "goVersion": go_version,
    "fipsModuleVersion": fips_version,
    "binaries": binaries,
}
with open(out, "w", encoding="utf-8") as f:
    json.dump(report, f, indent=2, sort_keys=True)
    f.write("\n")
print(f"fips-build-report: wrote {out} ({len(binaries)} binaries)")
PY
