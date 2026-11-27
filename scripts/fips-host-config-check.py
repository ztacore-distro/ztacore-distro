#!/usr/bin/env python3
"""Read-only observation of host kernel and OpenSSL FIPS configuration.

This script never changes host configuration and never claims FIPS validation.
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


def read_optional(path):
    file_path = Path(path)
    return file_path.read_text(encoding="utf-8") if file_path.is_file() else None


def kernel_check(text):
    if text is None:
        return "not_observed", "missing GRUB configuration file"
    for line in text.splitlines():
        if re.match(r"^\s*GRUB_CMDLINE_LINUX(_DEFAULT)?\s*=", line) and re.search(
            r"(?<![\w-])fips=1(?![\w-])", line
        ):
            return "pass", line.strip()
    return "fail", "no fips=1 on GRUB_CMDLINE_LINUX"


def provider_include_check(text):
    if text is None:
        return "not_observed", "missing OpenSSL configuration file"
    for line in text.splitlines():
        stripped = line.strip()
        if stripped.startswith(".include") and "fipsmodule.cnf" in stripped:
            return "pass", stripped
    return "fail", "no .include of a fipsmodule.cnf"


def section_body(text, name):
    section = re.search(r"^\s*\[" + re.escape(name) + r"\]\s*$", text, re.MULTILINE)
    if not section:
        return None
    body = text[section.end() :]
    next_section = re.search(r"^\s*\[", body, re.MULTILINE)
    if next_section:
        body = body[: next_section.start()]
    return body


def provider_activation_check(text):
    if text is None:
        return "not_observed", "missing OpenSSL configuration file"
    openssl_conf = re.search(
        r"^\s*openssl_conf\s*=\s*openssl_init\s*$", text, re.MULTILINE
    )
    init_body = section_body(text, "openssl_init")
    providers = bool(
        init_body
        and re.search(r"^\s*providers\s*=\s*provider_sect\s*$", init_body, re.MULTILINE)
    )
    provider_body = section_body(text, "provider_sect")
    fips_entry = bool(
        provider_body
        and re.search(r"^\s*fips\s*=\s*fips_sect\s*$", provider_body, re.MULTILINE)
    )
    if openssl_conf and providers and fips_entry:
        return (
            "pass",
            "openssl_conf = openssl_init; providers = provider_sect; fips = fips_sect",
        )
    return "fail", "provider_sect is not activated for fips"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--grub", required=True, help="path to the host GRUB configuration")
    parser.add_argument(
        "--openssl-config", required=True, help="path to the host OpenSSL configuration"
    )
    parser.add_argument("--output", required=True, help="JSON report path")
    args = parser.parse_args()

    grub_text = read_optional(args.grub)
    openssl_text = read_optional(args.openssl_config)

    definitions = [
        (
            "host.kernel.fips-arg",
            "fips=1 on GRUB_CMDLINE_LINUX or GRUB_CMDLINE_LINUX_DEFAULT",
            *kernel_check(grub_text),
        ),
        (
            "host.openssl.provider-include",
            ".include of a host-generated fipsmodule.cnf",
            *provider_include_check(openssl_text),
        ),
        (
            "host.openssl.provider-activation",
            "openssl_conf = openssl_init, providers = provider_sect in that section, and fips = fips_sect",
            *provider_activation_check(openssl_text),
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
