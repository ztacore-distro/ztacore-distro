#!/usr/bin/env python3
"""Generate the Iron Bank image inventory from vendored Helm subcharts.

Parses every vendored subchart's values.yaml (and the default rendered manifest)
to collect image references, normalizes them to canonical registry paths, and
emits a CSV with migration metadata.

Usage: python3 scripts/generate-ironbank-inventory.py [-o OUTPUT.csv]
"""

import argparse
import csv
import glob
import json
import os
import re
import subprocess
import tarfile
import tempfile

try:
    import yaml
except ImportError:
    raise SystemExit("PyYAML is required: pip3 install pyyaml")

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CHARTS_DIR = os.path.join(ROOT, "charts", "ztacore", "charts")
CHART = os.path.join(ROOT, "charts", "ztacore")
IB_REGISTRY = "registry1.dso.mil/ironbank"
MD_PATH = os.path.join(ROOT, "docs", "operations", "ironbank-image-inventory.md")
BEGIN = "<!-- BEGIN INVENTORY TABLE -->"
END = "<!-- END INVENTORY TABLE -->"

# Base-image migration policy by image family (IB-02 decision).
BASE_IMAGE_POLICY = [
    # ztacore-owned Go binaries already ship on digest-pinned ubi9/ubi-micro.
    (re.compile(r"classification-labeler|trust-bundle-sync|policy-evidence-collector|ztactl"), "ubi9/ubi-micro", "Digest-pinned UBI 9 micro; static Go binary; FIPS via boringcrypto (FP-02)"),
    (re.compile(r"spire|spiffe|oidc-discovery"), "ubi9/fips", "Go static binary; UBI 9 FIPS base + boringcrypto"),
    (re.compile(r"cilium|hubble|envoy|ztunnel"), "distroless-fips", "C/BPF datapath; distroless-fips minimizes attack surface"),
    (re.compile(r"gatekeeper|opa|curl"), "ubi9/fips", "Go static binary; UBI 9 FIPS base"),
    (re.compile(r"cert-manager|external-secrets|bitwarden"), "ubi9/fips", "Go static binary; UBI 9 FIPS base"),
    (re.compile(r"bash|wait-for-it|slim-toolkit|busybox|nginx|kubectl|csi-node-driver|startup-script|certgen|tornjak"), "ubi9-minimal/fips", "Utility/sidecar; UBI 9 minimal FIPS"),
]

# Short repository prefixes that map to canonical registry paths.
REPO_ALIASES = {
    "spiffe/": "ghcr.io/spiffe/",
    "openpolicyagent/": "docker.io/openpolicyagent/",
    "curlimages/": "docker.io/curlimages/",
    "chainguard/": "cgr.dev/chainguard/",
    "nginxinc/": "docker.io/nginxinc/",
    "nginx/": "docker.io/nginx/",
    "rancher/": "docker.io/rancher/",
    "sig-storage/": "registry.k8s.io/sig-storage/",
}


def policy_for(image):
    for pattern, base, rationale in BASE_IMAGE_POLICY:
        if pattern.search(image):
            return base, rationale
    return "ubi9/fips", "Default: UBI 9 FIPS approved base"


def walk_yaml(node, found):
    """Recursively collect (repository, tag) and inline image: refs from parsed YAML."""
    if isinstance(node, dict):
        repo = node.get("repository")
        tag = node.get("tag")
        if isinstance(repo, str) and repo and "/" in repo and "{{" not in repo:
            ref = repo
            if tag and isinstance(tag, (str, int)) and "{{" not in str(tag):
                ref += ":" + str(tag)
            found.add(ref)
        img = node.get("image")
        if isinstance(img, str) and "/" in img and ":" in img and "{{" not in img:
            found.add(img)
        for value in node.values():
            walk_yaml(value, found)
    elif isinstance(node, list):
        for value in node:
            walk_yaml(value, found)


def from_subcharts():
    found = set()
    with tempfile.TemporaryDirectory(prefix="ib-inventory-") as tmp:
        for tgz in sorted(glob.glob(os.path.join(CHARTS_DIR, "*.tgz"))):
            with tarfile.open(tgz) as tf:
                tf.extractall(tmp, filter="data")
        for dirpath, _, files in os.walk(tmp):
            if "values.yaml" in files:
                try:
                    data = yaml.safe_load(open(os.path.join(dirpath, "values.yaml"), encoding="utf-8"))
                except yaml.YAMLError:
                    data = None
                if data is not None:
                    walk_yaml(data, found)
            for fn in files:
                if not fn.endswith((".yaml", ".yml", ".tpl")):
                    continue
                path = os.path.join(dirpath, fn)
                try:
                    text = open(path, encoding="utf-8", errors="ignore").read()
                except OSError:
                    continue
                # Capture hardcoded image refs in templates/manifests. Skip obvious
                # example/comment/doc lines to avoid false positives.
                for line in text.splitlines():
                    stripped = line.lstrip()
                    if stripped.startswith("#"):
                        continue
                    m = re.search(r'^\s*image:\s*["\']?([^\s"\'{}#]+)["\']?', line)
                    if not m:
                        continue
                    ref = m.group(1)
                    if "{{" in ref or ref in ("null",):
                        continue
                    if "/" not in ref and ":" not in ref:
                        continue
                    # Heuristic: skip well-known doc/example images.
                    if any(x in ref for x in ("hello-world", "credential-helper")):
                        continue
                    if ":" in ref or "@sha256:" in ref:
                        found.add(ref)
    return found


def from_rendered():
    found = set()
    try:
        out = subprocess.check_output(
            ["helm", "template", "ib-inventory", CHART, "--namespace", "ztacore"],
            cwd=ROOT, stderr=subprocess.DEVNULL, text=True,
        )
    except (subprocess.CalledProcessError, FileNotFoundError):
        return found
    for m in re.finditer(r"^\s+image:\s*[\"']?([^\s\"']+)", out, re.M):
        ref = m.group(1).strip("\"'")
        if ref and "{{" not in ref and ":" in ref:
            found.add(ref)
    return found


def normalize(ref):
    ref = ref.strip().strip("\"'")
    for prefix, replacement in REPO_ALIASES.items():
        if ref.startswith(prefix):
            ref = replacement + ref[len(prefix):]
    if "/" not in ref:
        ref = "docker.io/library/" + ref
    return ref


def dedupe(refs):
    """Reduce to one canonical reference per component IB name.

    Prefers refs that carry an explicit version tag, then refs with a digest,
    so the inventory shows the most specific pinned reference available.
    """
    best = {}
    # sorted() makes tie-breaking deterministic: Python set iteration order
    # varies between runs, otherwise equal-score refs flip-flop in the CSV.
    for ref in sorted(refs):
        base, _, digest = ref.partition("@sha256:")
        short = base.split("/")[-1].split(":")[0]
        tagged = ":" in base and not base.endswith(":latest")
        score = (2 if tagged else 0) + (1 if digest else 0)
        if short not in best or score > best[short][0]:
            best[short] = (score, ref, digest)
    return [(name, ref, digest) for name, (_, ref, digest) in sorted(best.items())]


def resolve_digest(ref):
    """Resolve a full digest for ref via skopeo, returning sha256:... or ''."""
    image = ref.split("@sha256:")[0]
    try:
        p = subprocess.run(
            ["skopeo", "inspect", "--no-tags", f"docker://{image}"],
            capture_output=True, text=True, timeout=30,
        )
        if p.returncode != 0:
            return ""
        data = json.loads(p.stdout)
        return data.get("Digest", "")
    except Exception:
        return ""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("-o", "--output", default=os.path.join(ROOT, "docs", "operations", "ironbank-image-inventory.csv"))
    ap.add_argument("--resolve-digests", action="store_true", help="Resolve missing digests via skopeo inspect")
    args = ap.parse_args()

    refs = set()
    for ref in from_subcharts() | from_rendered():
        refs.add(normalize(ref))
    # Our own images (built from source, not in subcharts).
    for name in ("classification-labeler", "spire-trust-bundle-sync", "policy-evidence-collector", "ztactl"):
        refs.add(f"ghcr.io/ztacore-distro/{name}:latest")

    rows = []
    for i, (short, ref, digest) in enumerate(dedupe(refs), 1):
        if args.resolve_digests and not digest:
            resolved = resolve_digest(ref)
            if resolved:
                digest = resolved
                print(f"resolved {short}: {digest}")
        registry = ref.split("/", 1)[0]
        base, rationale = policy_for(short)
        rows.append({
            "#": i,
            "Component": short,
            "Current Image": ref.split("@sha256:")[0],
            "Pinned Digest": digest,
            "Current Registry": registry,
            "IB Target Registry": f"{IB_REGISTRY}/ztacore/{short}",
            "Proposed Base Image": base,
            "Migration Rationale": rationale,
            "Status": "Not Started",
        })

    os.makedirs(os.path.dirname(args.output), exist_ok=True)
    with open(args.output, "w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=list(rows[0].keys()))
        w.writeheader()
        w.writerows(rows)
    print(f"Wrote {len(rows)} image rows to {args.output}")

    # Keep the human-readable markdown table in lockstep with the CSV.
    if os.path.exists(MD_PATH):
        lines = [
            "| # | Component | Current image | Digest | Proposed base | IB target |",
            "|---|-----------|---------------|--------|---------------|-----------|",
        ]
        for r in rows:
            digest = r["Pinned Digest"] or "—"
            digest_display = digest[:12] if digest.startswith("sha256:") else digest
            lines.append(
                f"| {r['#']} | {r['Component']} | `{r['Current Image']}` | "
                f"`{digest_display}` | {r['Proposed Base Image']} | `{r['IB Target Registry']}` |"
            )
        doc = open(MD_PATH, encoding="utf-8").read()
        start, end = doc.index(BEGIN) + len(BEGIN), doc.index(END)
        doc = doc[:start] + "\n" + "\n".join(lines) + "\n" + doc[end:]
        with open(MD_PATH, "w", encoding="utf-8") as f:
            f.write(doc)
        print(f"Updated inventory table in {MD_PATH}")


if __name__ == "__main__":
    main()
