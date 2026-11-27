#!/usr/bin/env python3
"""Read-only audit of FIPS claims in user-facing documentation.

This script does not certify the system or validate cluster evidence.
"""

import argparse
import json
import re
import sys
from pathlib import Path

DISCLAIMER = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)
STATUSES = ("pass", "fail", "unknown", "not_observed", "not_applicable")
VALID = set(STATUSES)
OVERCLAIM_PHRASES = (
    "FIPS 140-3 certified system",
    "FIPS validated system",
    "CAVP vectors passed",
    "STIG scan passed",
    "all pods are Ready",
    "FIPS GA status achieved",
)
DEPRECATED_PATTERNS = (
    "GOEXPERIMENT=boringcrypto",
    "-tags=boringcrypto",
    "GODEBUG=fips140=on",
    "GODEBUG=fips140=only",
)
PROHIBITION_FILES = {
    "docs/development/fips-build.md",
    "docs/operations/fips-runtime-validation.md",
}
FIPS_RUNBOOK_RE = re.compile(r"docs/(development|operations)/fips-[^/]+\.md$")
STATUS_RE = re.compile(r'"status"\s*:\s*"([^"]+)"')


def scan_docs(root):
    docs = []
    readme = root / "README.md"
    paths = [readme] if readme.is_file() else []
    docs_dir = root / "docs"
    if docs_dir.is_dir():
        paths.extend(path for path in docs_dir.rglob("*.md") if path.is_file())
    for path in paths:
        rel = path.relative_to(root).as_posix()
        if rel.startswith("docs/superpowers/"):
            continue
        try:
            text = path.read_text(encoding="utf-8")
        except (OSError, UnicodeError):
            continue
        docs.append((rel, text))
    return docs


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", default=str(Path(__file__).resolve().parent.parent), help="repository root")
    parser.add_argument("--output", required=True, help="JSON report path")
    args = parser.parse_args()

    docs = scan_docs(Path(args.root))
    definitions = []

    if docs:
        definitions.append(
            (
                "docs.coverage.present",
                "user-facing documentation present",
                "pass",
                f"{len(docs)} Markdown document(s) scanned",
            )
        )
    else:
        definitions.append(
            (
                "docs.coverage.present",
                "user-facing documentation present",
                "not_observed",
                "no documentation found",
            )
        )

    found = sorted({f"{rel}: {phrase}" for rel, text in docs for phrase in OVERCLAIM_PHRASES if phrase in text})
    if not docs:
        claim_status, claim_observed = "not_observed", "no documentation found"
    elif found:
        claim_status, claim_observed = "fail", "forbidden claim phrases: " + ", ".join(found)
    else:
        claim_status, claim_observed = "pass", "no forbidden claim phrases observed"
    definitions.append(
        (
            "docs.claims.overclaim",
            "no forbidden test-result or certification claim phrases",
            claim_status,
            claim_observed,
        )
    )

    stale = sorted(
        {
            f"{rel}: {pattern}"
            for rel, text in docs
            if rel not in PROHIBITION_FILES
            for pattern in DEPRECATED_PATTERNS
            if pattern in text
        }
    )
    if not docs:
        crypto_status, crypto_observed = "not_observed", "no documentation found"
    elif stale:
        crypto_status, crypto_observed = "fail", "deprecated guidance: " + ", ".join(stale)
    else:
        crypto_status, crypto_observed = "pass", "no prescriptive deprecated crypto guidance observed"
    definitions.append(
        (
            "docs.crypto.deprecated-guidance",
            "no prescriptive deprecated crypto guidance outside prohibition docs",
            crypto_status,
            crypto_observed,
        )
    )

    runbooks = [(rel, text) for rel, text in docs if FIPS_RUNBOOK_RE.search(rel)]
    missing = sorted(rel for rel, text in runbooks if DISCLAIMER not in text)
    if not runbooks:
        disclaimer_status, disclaimer_observed = "not_observed", "no FIPS runbooks found"
    elif missing:
        disclaimer_status, disclaimer_observed = "fail", "runbooks without verbatim disclaimer: " + ", ".join(missing)
    else:
        disclaimer_status, disclaimer_observed = "pass", f"{len(runbooks)} FIPS runbook(s) carry the verbatim disclaimer"
    definitions.append(
        (
            "docs.disclaimer.fips-runbooks",
            "verbatim disclaimer in every FIPS runbook",
            disclaimer_status,
            disclaimer_observed,
        )
    )

    values = [value for _, text in docs for value in STATUS_RE.findall(text)]
    invalid = sorted({value for value in values if value not in VALID})
    if invalid:
        status_status, status_observed = "fail", "out-of-vocabulary status values: " + ", ".join(invalid)
    elif values:
        status_status, status_observed = "pass", f"{len(values)} status value(s) in the allowed vocabulary"
    else:
        status_status, status_observed = "not_observed", "no status values observed in docs"
    definitions.append(
        (
            "docs.status.vocabulary",
            "status values in pass|fail|unknown|not_observed|not_applicable",
            status_status,
            status_observed,
        )
    )

    checks = [
        {
            "id": check_id,
            "level": "L1",
            "expected": expected,
            "observed": observed,
            "status": status,
        }
        for check_id, expected, status, observed in definitions
    ]
    report = {
        "schemaVersion": 1,
        "disclaimer": DISCLAIMER,
        "checks": checks,
        "summary": {
            status: sum(1 for check in checks if check["status"] == status) for status in STATUSES
        },
    }

    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    return 1 if report["summary"]["fail"] else 0


if __name__ == "__main__":
    sys.exit(main())
