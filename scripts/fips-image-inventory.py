#!/usr/bin/env python3
"""Emit a simple FIPS image inventory JSON from chart values overlay."""
from __future__ import annotations

import argparse
import json
from pathlib import Path

try:
    import yaml  # type: ignore
except Exception:
    yaml = None


def load_yaml(path: Path):
    text = path.read_text(encoding="utf-8")
    if yaml:
        return yaml.safe_load(text)
    # Minimal fallback for simple key: value structures used in values-fips.yaml
    # Not a full YAML parser; only supports this overlay shape.
    data = {}
    stack = [(0, data)]
    last_key = None
    for raw in text.splitlines():
        if not raw.strip() or raw.lstrip().startswith("#"):
            continue
        indent = len(raw) - len(raw.lstrip(" "))
        line = raw.strip()
        if ":" not in line:
            continue
        k, v = line.split(":", 1)
        k = k.strip()
        v = v.strip().strip('"').strip("'")
        while stack and indent < stack[-1][0]:
            stack.pop()
        cur = stack[-1][1]
        if v == "":
            nxt = {}
            cur[k] = nxt
            stack.append((indent + 2, nxt))
            last_key = k
        else:
            cur[k] = v
            last_key = k
    return data


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--values", default="charts/ztacore/values-fips.yaml")
    ap.add_argument("--output", required=True)
    args = ap.parse_args()
    data = load_yaml(Path(args.values))
    vals = data or {}
    ops = vals.get("operators", {})
    images = []
    mapping = {
        "classificationLabeler": "classification-labeler",
        "spireTrustBundleSync": "spire-trust-bundle-sync",
        "policyEvidenceCollector": "policy-evidence-collector",
    }
    for key, component in mapping.items():
        img = (ops.get(key) or {}).get("image") or {}
        images.append({
            "component": component,
            "type": "owned",
            "repository": img.get("repository"),
            "tag": img.get("tag"),
            "digest": img.get("digest"),
            "source": "values-fips.yaml",
        })

    def norm_repo(img: dict):
        repo = img.get("repository")
        registry = img.get("registry")
        if repo and registry and not str(repo).startswith(str(registry)):
            return f"{registry}/{repo}".strip("/")
        return repo

    upstream = [
        ("spire-server", (vals.get("spire") or {}).get("spire-server", {}).get("image") or {}),
        ("spire-agent", (vals.get("spire") or {}).get("spire-agent", {}).get("image") or {}),
        ("gatekeeper", (vals.get("gatekeeper") or {}).get("image") or {}),
        ("cilium", (vals.get("cilium") or {}).get("image") or {}),
    ]
    for component, img in upstream:
        if not img:
            continue
        repo = norm_repo(img)
        tag = img.get("tag")
        digest = img.get("digest")
        if not any([repo, tag, digest]):
            continue
        images.append({
            "component": component,
            "type": "upstream",
            "repository": repo,
            "tag": tag,
            "digest": digest,
            "source": "values-fips.yaml",
        })
    out = Path(args.output)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps({"images": images}, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(f"fips-image-inventory: wrote {out}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())