#!/usr/bin/env python3
"""Read-only validation of a generated OSCAL evidence document.

This script does not validate against the OSCAL schema or certify the system.
"""

import argparse
import json
import sys
from pathlib import Path

DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")
VALID = {"pass", "fail", "unknown", "not_observed", "not_applicable"}
FORBIDDEN = (
    "FIPS 140-3 certified system",
    "CAVP tests pass",
    "all pods Ready",
    "STIG scan passed",
)


def load_doc(path):
    if not path.is_file():
        return "not_observed", "no OSCAL document supplied", None
    try:
        text = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError):
        return "not_observed", "OSCAL document could not be read", None
    if not text.strip():
        return "fail", "OSCAL document is empty", None
    try:
        doc = json.loads(text)
    except json.JSONDecodeError:
        return "fail", "OSCAL document is not valid JSON", None
    if not isinstance(doc, dict) or not isinstance(doc.get("component-definition"), dict):
        return "fail", "missing component-definition object", None
    return "pass", "component-definition object present", doc


def version_check(doc):
    if doc is None:
        return "not_observed", "no OSCAL document supplied"
    metadata = doc["component-definition"].get("metadata")
    if not isinstance(metadata, dict):
        return "fail", "missing metadata object"
    if metadata.get("oscal-version") != "1.1.3":
        return "fail", "declared OSCAL version is not 1.1.3"
    return "pass", "declared OSCAL version is 1.1.3"


def disclaimer_check(doc):
    if doc is None:
        return "not_observed", "no OSCAL document supplied"
    metadata = doc["component-definition"].get("metadata")
    props = metadata.get("props") if isinstance(metadata, dict) else None
    if isinstance(props, list) and any(
        isinstance(prop, dict) and prop.get("value") == DISCLAIMER for prop in props
    ):
        return "pass", "verbatim disclaimer present in metadata props"
    return "fail", "verbatim disclaimer missing from metadata props"


def status_check(doc):
    if doc is None:
        return "not_observed", "no OSCAL document supplied"
    cd = doc["component-definition"]
    containers = []
    metadata = cd.get("metadata")
    if isinstance(metadata, dict):
        containers.append(metadata)
    components = cd.get("components")
    if isinstance(components, list):
        containers.extend(c for c in components if isinstance(c, dict))
    values = []
    for container in containers:
        props = container.get("props")
        if not isinstance(props, list):
            continue
        for prop in props:
            if not isinstance(prop, dict):
                continue
            name = prop.get("name", "")
            if name == "fips-status" or (isinstance(name, str) and name.endswith(":status")):
                values.append(prop.get("value"))
    if not values:
        return "unknown", "no status properties observed"
    invalid = [value for value in values if value not in VALID]
    if invalid:
        return "fail", f"out-of-vocabulary status values: {invalid}"
    return "pass", f"{len(values)} status value(s) in the allowed vocabulary"


def overclaim_check(doc):
    if doc is None:
        return "not_observed", "no OSCAL document supplied"
    text = json.dumps(doc)
    found = [phrase for phrase in FORBIDDEN if phrase in text]
    if found:
        return "fail", f"forbidden claim phrases: {found}"
    return "pass", "no forbidden claim phrases observed"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", required=True, help="OSCAL component-definition JSON")
    parser.add_argument("--output", required=True, help="JSON report path")
    args = parser.parse_args()

    shape_status, shape_observed, doc = load_doc(Path(args.input))
    definitions = [
        (
            "oscal.shape.document",
            "component-definition object present",
            shape_status,
            shape_observed,
        ),
        (
            "oscal.version.declared",
            "declared OSCAL version is 1.1.3 (structural check only)",
            *version_check(doc),
        ),
        (
            "oscal.disclaimer.present",
            "verbatim disclaimer present in metadata props",
            *disclaimer_check(doc),
        ),
        (
            "oscal.status.vocabulary",
            "status values in pass|fail|unknown|not_observed|not_applicable",
            *status_check(doc),
        ),
        (
            "oscal.claims.overclaim",
            "no forbidden test-result or certification claim phrases",
            *overclaim_check(doc),
        ),
    ]
    checks = [
        {
            "id": name,
            "level": "L1",
            "expected": expected,
            "observed": observed,
            "status": status,
        }
        for name, expected, status, observed in definitions
    ]
    report = {
        "schemaVersion": 1,
        "disclaimer": DISCLAIMER,
        "checks": checks,
        "summary": {
            status: sum(1 for check in checks if check["status"] == status)
            for status in STATUSES
        },
    }

    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    return 1 if report["summary"]["fail"] else 0


if __name__ == "__main__":
    sys.exit(main())
