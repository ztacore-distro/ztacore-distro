# Iron Bank Image Inventory

**Task:** IB-01 (Sprint 1)  
**Generated:** 2026-11-21 by `scripts/generate-ironbank-inventory.py`; refreshed 2026-11-23 with `--resolve-digests`  
**Machine-readable source:** [`ironbank-image-inventory.csv`](ironbank-image-inventory.csv)  
**Target registry:** `registry1.dso.mil/ironbank/ztacore`

## Purpose

Authoritative inventory of every container image referenced by the `ztacore`
Helm chart — including default-rendered images and optional images declared in
vendored subchart values. Each row maps the upstream image to its Iron Bank
target and proposed FIPS-capable base image, per the
[base image migration decision](../architecture/ironbank-base-image-decisions.md).

## Regenerating

```bash
python3 scripts/generate-ironbank-inventory.py
# writes docs/operations/ironbank-image-inventory.csv
```

The generator parses all `charts/ztacore/charts/*.tgz` subchart `values.yaml`
files with PyYAML and merges them with `helm template` output. It deduplicates
by component name, preferring explicitly-tagged and digest-pinned references.

## Summary

| Metric | Value |
|--------|-------|
| Unique components | 40 |
| Upstream registries | `cgr.dev`, `docker.io`, `ghcr.io`, `quay.io`, `registry.k8s.io` |
| ztacore-owned images | 4 |
| Baseline third-party images | 36 |
| Proposed `ubi9/fips` | see CSV |
| Proposed `distroless-fips` | see CSV |
| Proposed `ubi9-minimal/fips` | see CSV |

> **Reconciliation (2026-11-23):** The P0 tracker originally estimated 47 images. The generator currently discovers **40 unique component images** from vendored subchart values, templates, and `helm template` renders, plus owned images. Template-scan false positives (doc/example refs like `hello-world`, `rolesanywhere/credential-helper`) are excluded. Remaining delta likely reflects estimate variance and/or optional images not enabled in current renders; reconcile against Iron Bank catalog and deployment profiles during IB-02/IB-06+ review. The CSV is the living source of truth.

## Full inventory

The table below is rendered from the CSV. Use the CSV for spreadsheet import
and automated validation.

<!-- BEGIN INVENTORY TABLE -->
| # | Component | Current image | Digest | Proposed base | IB target |
|---|-----------|---------------|--------|---------------|-----------|
| 1 | bash | `cgr.dev/chainguard/bash:latest` | `96ab1600d945b4a99c8610b5c8b31e346da63dc20573a26bb0777dd0190db5d4` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/bash` |
| 2 | bitwarden-sdk-server | `ghcr.io/external-secrets/bitwarden-sdk-server` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/bitwarden-sdk-server` |
| 3 | busybox | `docker.io/library/busybox:1.38.0` | `sha256:a4625` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/busybox` |
| 4 | cert-manager-cainjector | `quay.io/jetstack/cert-manager-cainjector:v1.21.3` | `sha256:083d0` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/cert-manager-cainjector` |
| 5 | cert-manager-controller | `quay.io/jetstack/cert-manager-controller:v1.21.3` | `sha256:9f4f9` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/cert-manager-controller` |
| 6 | cert-manager-startupapicheck | `quay.io/jetstack/cert-manager-startupapicheck:v1.21.3` | `sha256:1c519` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/cert-manager-startupapicheck` |
| 7 | cert-manager-webhook | `quay.io/jetstack/cert-manager-webhook:v1.21.3` | `sha256:055ac` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/cert-manager-webhook` |
| 8 | certgen | `quay.io/cilium/certgen:v0.4.14` | `sha256:2f899` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/certgen` |
| 9 | cilium | `quay.io/cilium/cilium:v1.20.5` | `aa72499f075ad729947ea91b026218aceba24f1a8e4534bf36b8368c7c561526` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/cilium` |
| 10 | cilium-envoy | `quay.io/cilium/cilium-envoy:v1.39.6-1794557904-dee711ff0e84b106edd0abcdd71961af1b870359` | `bdef13043ebaa7b9dcd8e3a86be41080bb5369e017cd759a12daf89e2b8fafe7` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/cilium-envoy` |
| 11 | classification-labeler | `ghcr.io/ztacore-distro/classification-labeler:latest` | `sha256:13e39` | ubi9/ubi-micro | `registry1.dso.mil/ironbank/ztacore/classification-labeler` |
| 12 | clustermesh-apiserver | `quay.io/cilium/clustermesh-apiserver:v1.20.5` | `sha256:2c569` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/clustermesh-apiserver` |
| 13 | csi-node-driver-registrar | `registry.k8s.io/sig-storage/csi-node-driver-registrar:v2.8.0` | `sha256:f6717` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/csi-node-driver-registrar` |
| 14 | curl | `docker.io/curlimages/curl:8.20.0` | `sha256:b3f1f` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/curl` |
| 15 | external-secrets | `ghcr.io/external-secrets/external-secrets:v2.15.0` | `sha256:6888f` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/external-secrets` |
| 16 | fake-reader | `ghcr.io/open-policy-agent/fake-reader:latest` | `sha256:b09da` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/fake-reader` |
| 17 | gatekeeper | `docker.io/openpolicyagent/gatekeeper:v3.23.1` | `sha256:dfc6f` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/gatekeeper` |
| 18 | gatekeeper-crds | `docker.io/openpolicyagent/gatekeeper-crds:v3.23.1` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/gatekeeper-crds` |
| 19 | hubble-relay | `quay.io/cilium/hubble-relay:v1.20.5` | `d0b3f5b944adc4a79f82ac51bcdc2d723b734c2c97872d8551626ad48b3c5538` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/hubble-relay` |
| 20 | hubble-ui | `quay.io/cilium/hubble-ui:v0.13.6` | `sha256:049a8` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/hubble-ui` |
| 21 | hubble-ui-backend | `quay.io/cilium/hubble-ui-backend:v0.13.6` | `sha256:83b3f` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/hubble-ui-backend` |
| 22 | kubectl | `docker.io/rancher/kubectl:v1.36.2` | `—` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/kubectl` |
| 23 | nginx-prometheus-exporter | `docker.io/nginx/nginx-prometheus-exporter:0.11.0` | `sha256:131c2` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/nginx-prometheus-exporter` |
| 24 | nginx-unprivileged | `docker.io/nginxinc/nginx-unprivileged:1.24.0-alpine` | `sha256:be76a` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/nginx-unprivileged` |
| 25 | oidc-discovery-provider | `ghcr.io/spiffe/oidc-discovery-provider` | `—` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/oidc-discovery-provider` |
| 26 | operator | `quay.io/cilium/operator:v1.20.5` | `sha256:15637` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/operator` |
| 27 | operator-generic | `quay.io/cilium/operator-generic:v1.20.5` | `c6e7de6665aa9701db86c4fe46828a75a0d167afe084a9ffb5bce34b2c4fa8c4` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/operator-generic` |
| 28 | policy-evidence-collector | `ghcr.io/ztacore-distro/policy-evidence-collector:latest` | `sha256:9179b` | ubi9/ubi-micro | `registry1.dso.mil/ironbank/ztacore/policy-evidence-collector` |
| 29 | slim-toolkit-debug | `cgr.dev/chainguard/slim-toolkit-debug:latest` | `d717d0a2c88518f8e36d9cfe1571639a40617e8c4291e34876d46bdeefb1ab5a` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/slim-toolkit-debug` |
| 30 | spiffe-csi-driver | `ghcr.io/spiffe/spiffe-csi-driver:0.2.3` | `sha256:41441` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/spiffe-csi-driver` |
| 31 | spire-agent | `ghcr.io/spiffe/spire-agent:1.15.5` | `sha256:3652c` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/spire-agent` |
| 32 | spire-controller-manager | `ghcr.io/spiffe/spire-controller-manager:0.2.3` | `sha256:9d2b6` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/spire-controller-manager` |
| 33 | spire-server | `ghcr.io/spiffe/spire-server:1.15.5` | `sha256:584a9` | ubi9/fips | `registry1.dso.mil/ironbank/ztacore/spire-server` |
| 34 | spire-trust-bundle-sync | `ghcr.io/ztacore-distro/spire-trust-bundle-sync:latest` | `sha256:08b16` | ubi9/ubi-micro | `registry1.dso.mil/ironbank/ztacore/spire-trust-bundle-sync` |
| 35 | startup-script | `quay.io/cilium/startup-script:1782916218-36ae25f` | `sha256:f99e2` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/startup-script` |
| 36 | tornjak-backend | `ghcr.io/spiffe/tornjak-backend:v1.2.2` | `sha256:26510` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/tornjak-backend` |
| 37 | tornjak-frontend | `ghcr.io/spiffe/tornjak-frontend` | `sha256:0d1e0` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/tornjak-frontend` |
| 38 | wait-for-it | `cgr.dev/chainguard/wait-for-it:latest` | `deeaccb164a67a4d7f585c4d416641b1f422c029911a29d72beae28221f823df` | ubi9-minimal/fips | `registry1.dso.mil/ironbank/ztacore/wait-for-it` |
| 39 | ztactl | `ghcr.io/ztacore-distro/ztactl:latest` | `sha256:4a8c2` | ubi9/ubi-micro | `registry1.dso.mil/ironbank/ztacore/ztactl` |
| 40 | ztunnel | `quay.io/cilium/ztunnel:v1.0.0` | `sha256:884de` | distroless-fips | `registry1.dso.mil/ironbank/ztacore/ztunnel` |
<!-- END INVENTORY TABLE -->

## Migration status tracking

Update the `Status` column in the CSV as images are rebased and submitted:

| Status | Meaning |
|--------|---------|
| `Not Started` | Upstream image; no migration work done |
| `In Progress` | Rebase Dockerfile/build pipeline under development |
| `Rebased` | FIPS base image builds and smoke test passes |
| `Scanned` | Trivy/Checkov gates pass |
| `Submitted` | Included in Iron Bank submission package |
| `Approved` | Iron Bank portal shows Approved |
