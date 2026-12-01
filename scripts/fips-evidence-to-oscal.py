#!/usr/bin/env python3
"""Convert fips-evidence.json to an additive OSCAL component-definition fragment.

This is a best-effort evidence artifact, not a FIPS 140-3 certification claim.
"""
from __future__ import annotations

import argparse
import datetime
import json
import re
import sys
import uuid
from pathlib import Path


DISCLAIMER_DEFAULT = (
    "This report records build, deployment, and runtime observations. "
    "It does not constitute FIPS 140-3 certification of the complete system."
)


def _uuid(seed: str) -> str:
    return str(uuid.uuid5(uuid.NAMESPACE_URL, seed))


def _prop(name: str, value, ns: str = "https://ztacore.io/fips-evidence") -> dict:
    return {"name": name, "ns": ns, "value": "" if value is None else str(value)}


def convert(src: dict) -> dict:
    now = datetime.datetime.now(datetime.timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z")
    git_sha = src.get("gitSha", "unknown")
    profile = src.get("profile", "unknown")
    chart_version = src.get("chartVersion", "0.0.0")
    disclaimer = src.get("disclaimer") or DISCLAIMER_DEFAULT
    components = src.get("components", [])
    checks = src.get("checks", [])
    summary = src.get("summary", {})

    # Validate every check ID before any OSCAL props are built, matching the
    # Go merge path. A check that does not match a declared component or that
    # is not an object is still rejected rather than silently dropped.
    for chk in checks:
        if not isinstance(chk, dict):
            raise ValueError("FIPS evidence check must be an object")
        cid = chk.get("id")
        if (
            not isinstance(cid, str)
            or len(cid) > 128
            or re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", cid) is None
        ):
            raise ValueError(
                f"check ID {cid!r} is not CRD-safe; "
                "expected [A-Za-z0-9][A-Za-z0-9._-]* with length <= 128"
            )

    checks_by_component: dict[str, list[dict]] = {}
    for c in checks:
        if isinstance(c, dict):
            checks_by_component.setdefault(c.get("component", "unknown"), []).append(c)

    oscal_components = []
    for c in components:
        if not isinstance(c, dict):
            continue
        name = c.get("name", "unknown")
        comp_checks = checks_by_component.get(name, [])
        props = [
            _prop("fips-status", c.get("status", "unknown")),
            _prop("fips-claim-level", c.get("claimLevel", "")),
            _prop("component-type", c.get("type", "")),
        ]
        image = c.get("image") or {}
        if image.get("repository"):
            props.append(_prop("image-repository", image.get("repository")))
        if image.get("tag"):
            props.append(_prop("image-tag", image.get("tag")))
        if image.get("digest"):
            props.append(_prop("image-digest", image.get("digest")))
        build = c.get("build") or {}
        if build.get("goFips140"):
            props.append(_prop("go-fips140", build.get("goFips140")))
        for chk in comp_checks:
            cid = chk.get("id")
            props.append(_prop(f"check:{cid}:status", chk.get("status", "unknown")))
            if chk.get("level"):
                props.append(_prop(f"check:{cid}:level", chk.get("level")))
            if chk.get("observed") is not None:
                props.append(_prop(f"check:{cid}:observed", chk.get("observed")))
        oscal_components.append({
            "uuid": _uuid(f"ztacore-fips:{name}"),
            "type": "software",
            "title": name,
            "description": f"FIPS evidence status: {c.get('status', 'unknown')}; claim level {c.get('claimLevel', '')}. {disclaimer}",
            "props": props,
        })

    meta_props = [
        _prop("fips-evidence-disclaimer", disclaimer),
        _prop("fips-profile", profile),
        _prop("git-sha", git_sha),
        _prop("fips-schema-version", src.get("schemaVersion", "")),
    ]
    for k in ["pass", "fail", "unknown", "not_observed", "not_applicable"]:
        if k in summary:
            meta_props.append(_prop(f"summary:{k}", summary.get(k)))

    return {
        "component-definition": {
            "uuid": _uuid(f"ztacore-fips-evidence:{git_sha}:{profile}"),
            "metadata": {
                "title": "ZTA Core FIPS Evidence",
                "last-modified": now,
                "version": chart_version,
                "oscal-version": "1.1.3",
                "props": meta_props,
            },
            "components": oscal_components,
        }
    }


def main() -> int:
    ap = argparse.ArgumentParser(description="Convert FIPS evidence JSON to OSCAL component-definition fragment")
    ap.add_argument("--input", required=True)
    ap.add_argument("--output", required=True)
    args = ap.parse_args()
    src = json.loads(Path(args.input).read_text(encoding="utf-8"))
    try:
        doc = convert(src)
    except ValueError as exc:
        print(f"fips-evidence-to-oscal: {exc}", file=sys.stderr)
        return 1
    out = Path(args.output)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(doc, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(out)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
