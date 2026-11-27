#!/usr/bin/env python3
"""Generate machine-readable FIPS evidence report (L0/L1 focused, optional runtime merge)."""
from __future__ import annotations

import argparse
import datetime
import json
import re
import subprocess
from pathlib import Path


DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = {"pass", "fail", "unknown", "not_observed", "not_applicable"}
SEVERITY = {"fail": 4, "unknown": 3, "not_observed": 2, "not_applicable": 1, "pass": 0}
SPIRE_APPROVED_KEY_TYPES = ("EC_P256", "EC_P384", "RSA_2048", "RSA_4096")
UPSTREAM_COMPONENTS = {"spire-server", "spire-agent", "gatekeeper", "cilium", "cedar"}


def load_json(path: Path):
    with path.open("r", encoding="utf-8") as f:
        return json.load(f)


def git_sha(root: Path) -> str:
    try:
        return subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()
    except Exception:
        return "unknown"


def normalize_inventory(data):
    if isinstance(data, dict) and isinstance(data.get("images"), list):
        return data["images"]
    if isinstance(data, list):
        return data
    raise ValueError("image inventory must be an object with 'images' list or a list")


def component_name_from_binary(path: str) -> str:
    p = Path(path)
    if p.name == "ztactl":
        return "ztactl"
    # operators/<name>/bin/fips/manager
    parts = p.parts
    if "operators" in parts:
        i = parts.index("operators")
        if i + 1 < len(parts):
            return parts[i + 1]
    return p.stem


def merge_status(current: str, incoming: str) -> str:
    if SEVERITY.get(incoming, 3) > SEVERITY.get(current, 3):
        return incoming
    return current


def spire_config_check(img: dict) -> dict:
    """Build the L1 SPIRE server config check from inventory facts; never raises."""
    config = img.get("config")
    if not isinstance(config, dict):
        config = {}
    observed = config.get("caKeyType")
    if observed is None:
        status = "unknown"
    elif observed in SPIRE_APPROVED_KEY_TYPES:
        status = "pass"
    else:
        status = "fail"
    return {
        "id": "spire-server.config.caKeyType",
        "component": "spire-server",
        "level": "L1",
        "expected": ", ".join(SPIRE_APPROVED_KEY_TYPES),
        "observed": observed,
        "status": status,
    }


def upstream_checks(img: dict) -> list:
    """Build L1 provenance/config checks for an upstream inventory entry; never raises."""
    name = img.get("component") or img.get("name") or "unknown"
    provenance = img.get("provenance")
    if not isinstance(provenance, dict):
        provenance = None

    checks = []
    if provenance is None:
        provenance_status = "unknown"
    elif provenance.get("verification") == "rejected":
        provenance_status = "fail"
    else:
        digest = provenance.get("imageDigest")
        complete = all(
            isinstance(provenance.get(field), str) and provenance[field].strip()
            for field in ("vendor", "imageDigest", "attestationRef", "verification")
        )
        digest_valid = isinstance(digest, str) and bool(re.match(r"^sha256:[0-9a-f]{64}$", digest))
        provenance_status = (
            "pass"
            if complete and provenance.get("verification") == "vendor-attested" and digest_valid
            else "unknown"
        )

    checks.append({
        "id": f"{name}.provenance",
        "component": name,
        "level": "L1",
        "expected": "vendor + sha256 image digest + attestation reference + verification=vendor-attested",
        "observed": provenance,
        "status": provenance_status,
    })
    checks.append({
        "id": f"{name}.fips-capability",
        "component": name,
        "level": "L1",
        "expected": "vetted vendor FIPS validation",
        "observed": provenance,
        "status": "unknown",
        "reason": "Upstream component: no in-repo FIPS validation; vendor attestation required.",
    })

    if name == "cilium":
        config = img.get("config")
        encryption = config.get("encryption") if isinstance(config, dict) else None
        if not isinstance(encryption, dict):
            encryption_facts = None
            encryption_status = "unknown"
        else:
            encryption_facts = encryption
            enabled = encryption.get("enabled")
            cipher = encryption.get("type")
            node_encryption = encryption.get("nodeEncryption")
            if enabled is True and cipher in ("wireguard", "ipsec") and node_encryption is True:
                encryption_status = "pass"
            elif enabled is True and cipher is not None and cipher not in ("wireguard", "ipsec"):
                encryption_status = "fail"
            else:
                encryption_status = "unknown"
        checks.append({
            "id": "cilium.config.encryption",
            "component": "cilium",
            "level": "L1",
            "expected": "enabled wireguard|ipsec with nodeEncryption",
            "observed": encryption_facts,
            "status": encryption_status,
        })

    return checks


def merge_runtime_report(report_path: Path, components: list, checks: list):
    data = load_json(report_path)
    runtime_checks = data.get("checks", [])
    if not isinstance(runtime_checks, list):
        raise ValueError(f"runtime report checks must be a list: {report_path}")
    by_name = {c.get("name"): c for c in components}
    for rc in runtime_checks:
        if not isinstance(rc, dict):
            continue
        status = rc.get("status", "unknown")
        if status not in STATUSES:
            status = "unknown"
        check = dict(rc)
        check["status"] = status
        check.setdefault("sourceReport", str(report_path))
        checks.append(check)
        comp_name = rc.get("component") or rc.get("name")
        if not comp_name:
            continue
        if comp_name not in by_name:
            comp = {
                "name": comp_name,
                "type": "runtime-probe",
                "image": {},
                "claimLevel": rc.get("level", "L2"),
                "status": status,
                "limitations": ["Runtime-observed only; not a certification claim."],
            }
            components.append(comp)
            by_name[comp_name] = comp
        else:
            comp = by_name[comp_name]
            comp["status"] = merge_status(comp.get("status", "unknown"), status)
            if rc.get("level"):
                comp["claimLevel"] = rc.get("level")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--build-report", required=True)
    ap.add_argument("--image-inventory", required=True)
    ap.add_argument("--output", required=True)
    ap.add_argument("--profile", default="fips")
    ap.add_argument("--chart-version", default="unknown")
    ap.add_argument("--runtime-report", action="append", default=[], help="Optional runtime smoke/probe JSON to merge (repeatable)")
    args = ap.parse_args()

    root = Path(__file__).resolve().parent.parent
    build_path = Path(args.build_report)
    inv_path = Path(args.image_inventory)
    out_path = Path(args.output)

    if not build_path.exists():
        raise SystemExit(f"fips-evidence-report: FAIL: missing build report: {build_path}")
    if not inv_path.exists():
        raise SystemExit(f"fips-evidence-report: FAIL: missing image inventory: {inv_path}")

    build = load_json(build_path)
    inv = normalize_inventory(load_json(inv_path))

    binaries = build.get("binaries", [])
    build_by_component = {}
    for b in binaries:
        name = component_name_from_binary(b.get("path", ""))
        build_by_component[name] = b

    components = []
    checks = []

    for img in inv:
        name = img.get("component") or img.get("name") or img.get("repository", "unknown")
        repo = img.get("repository")
        tag = img.get("tag")
        digest = img.get("digest")
        b = build_by_component.get(name)
        comp = {
            "name": name,
            "type": "owned" if b else (img.get("type") or "upstream"),
            "image": {"repository": repo, "tag": tag, "digest": digest},
            "claimLevel": "L1",
            "status": "unknown",
            "limitations": [],
        }
        if b:
            gofips = b.get("goFips140")
            l0_pass = gofips == build.get("fipsModuleVersion", "v1.26.0")
            checks.append({
                "id": f"{name}.build.gofips140",
                "component": name,
                "level": "L0",
                "expected": build.get("fipsModuleVersion", "v1.26.0"),
                "observed": gofips,
                "status": "pass" if l0_pass else "fail",
            })
            is_fips_image = (tag == "fips") or (isinstance(digest, str) and "fips" in digest)
            checks.append({
                "id": f"{name}.deploy.image",
                "component": name,
                "level": "L1",
                "expected": "fips image tag/digest",
                "observed": digest or tag,
                "status": "pass" if is_fips_image else "unknown",
            })
            comp["status"] = "pass" if l0_pass and is_fips_image else ("fail" if not l0_pass else "unknown")
            comp["build"] = {"path": b.get("path"), "sha256": b.get("sha256"), "goFips140": gofips}
        else:
            comp["limitations"].append(
                "Upstream component: no ZTA Core-owned build report. FIPS capability requires vetted image provenance/vendor attestation; runtime checks may be not_observed."
            )
            checks.append({
                "id": f"{name}.deploy.image",
                "component": name,
                "level": "L1",
                "expected": "vetted FIPS-capable image with provenance/digest",
                "observed": digest or tag or repo,
                "status": "unknown",
            })
        if name == "spire-server":
            spire_check = spire_config_check(img)
            checks.append(spire_check)
            if spire_check["status"] == "fail":
                comp["status"] = merge_status(comp["status"], "fail")
        if img.get("type") == "upstream" or name in UPSTREAM_COMPONENTS:
            for check in upstream_checks(img):
                checks.append(check)
                if check["status"] == "fail":
                    comp["status"] = merge_status(comp["status"], "fail")
        components.append(comp)

    for rr in args.runtime_report:
        rr_path = Path(rr)
        if not rr_path.exists():
            raise SystemExit(f"fips-evidence-report: FAIL: missing runtime report: {rr_path}")
        merge_runtime_report(rr_path, components, checks)

    summary = {s: 0 for s in STATUSES}
    for c in components:
        summary[c["status"]] = summary.get(c["status"], 0) + 1

    report = {
        "schemaVersion": 1,
        "generatedAt": datetime.datetime.now(datetime.timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z"),
        "gitSha": build.get("gitSha") or git_sha(root),
        "chartVersion": args.chart_version,
        "profile": args.profile,
        "disclaimer": DISCLAIMER,
        "components": components,
        "checks": checks,
        "summary": summary,
    }

    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(f"fips-evidence-report: wrote {out_path}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
