# Iron Bank Submission Checklist — ZTA Core Distro

**Version:** 1.0 (Submission Ready)  
**Target:** Defense Industrial Base (Iron Bank) for DoD Impact Levels 4 & 5  
**Submission Target:** Q1 2027

---

## Submission Package Overview

| Component | Artifact | Format | Location |
|-----------|----------|--------|----------|
| **Helm Chart** | `ztacore-<version>.tgz` | `.tgz` | `charts/ztacore/` |
| **Values File** | `values-ironbank.yaml` | YAML | `charts/ztacore/` |
| **SBOMs** | SPDX + CycloneDX (all images) | JSON | `dist/sbom/` |
| **Signatures** | Cosign signatures (images, charts, SBOMs) | `.sig` + Rekor | `dist/signatures/` |
| **OSCAL Evidence** | Component Definition + POA&M | JSON | `dist/evidence/` |
| **STIG Report** | SARIF + HTML | SARIF/HTML | `dist/compliance/` |
| **Documentation** | README, Values Schema, Upgrade Guide | MD/JSON | `charts/ztacore/` |

---

## Phase 1: Pre-Submission Validation (Internal)

### 1.1 Image Compliance ✅ ALL MUST PASS

| Check | Tool | Threshold | Status | Evidence |
|-------|------|-----------|--------|----------|
| **Base Image Approval** | Manual | All from Iron Bank approved list (UBI, distroless) | ☐ | Image inventory spreadsheet |
| **Multi-Arch Build** | Docker Buildx | amd64 + arm64 for all 47 images | ☐ | Build logs + manifest digests |
| **Vulnerability Scan** | Trivy | **Zero CVEs > Medium** | ☐ | Trivy SARIF reports |
| **Configuration Scan** | Checkov | **Zero Critical/High** (DoD policies) | ☐ | Checkov SARIF reports |
| **Kubernetes Security** | kube-score | **Score > 9/10** all charts | ☐ | kube-score output |
| **Helm Lint** | helm lint | **Zero errors/warnings** | ☐ | helm lint output |
| **SBOM Generation** | syft | SPDX + CycloneDX per image | ☐ | SBOM files in `dist/sbom/` |
| **Cosign Signing** | cosign | Keyless (GitHub OIDC) + Rekor entry | ☐ | Signature verification logs |
| **SLSA Provenance** | slsa-github-generator | **SLSA Level 3** | ☐ | Provenance attestations |

### 1.2 Image Inventory (47 Images — Must All Pass)

| # | Component | Current Registry | Target IB Registry | Base Image | Status |
|---|-----------|------------------|-------------------|------------|--------|
| 1 | spire-server | ghcr.io/ztacore/spire-server | registry.ironbank.mil/ztacore/spire-server | UBI 9 FIPS | ☐ |
| 2 | spire-agent | ghcr.io/ztacore/spire-agent | registry.ironbank.mil/ztacore/spire-agent | UBI 9 FIPS | ☐ |
| 3 | spire-oidc-discovery-provider | ghcr.io/ztacore/oidc-provider | registry.ironbank.mil/ztacore/oidc-provider | UBI 9 FIPS | ☐ |
| 4 | cilium | ghcr.io/ztacore/cilium | registry.ironbank.mil/ztacore/cilium | distroless-fips | ☐ |
| 5 | cilium-operator | ghcr.io/ztacore/cilium-operator | registry.ironbank.mil/ztacore/cilium-operator | distroless-fips | ☐ |
| 6 | cilium-envoy | ghcr.io/ztacore/cilium-envoy | registry.ironbank.mil/ztacore/cilium-envoy | distroless-fips | ☐ |
| 7 | gatekeeper-controller | ghcr.io/ztacore/gatekeeper-controller | registry.ironbank.mil/ztacore/gatekeeper-controller | UBI 9 FIPS | ☐ |
| 8 | gatekeeper-audit | ghcr.io/ztacore/gatekeeper-audit | registry.ironbank.mil/ztacore/gatekeeper-audit | UBI 9 FIPS | ☐ |
| 9 | gatekeeper-webhook | ghcr.io/ztacore/gatekeeper-webhook | registry.ironbank.mil/ztacore/gatekeeper-webhook | UBI 9 FIPS | ☐ |
| 10 | cedar-sidecar | ghcr.io/ztacore/cedar-sidecar | registry.ironbank.mil/ztacore/cedar-sidecar | distroless-fips | ☐ |
| 11 | classification-labeler | ghcr.io/ztacore/classification-labeler | registry.ironbank.mil/ztacore/classification-labeler | distroless-fips | ☐ |
| 12 | trust-bundle-sync | ghcr.io/ztacore/trust-bundle-sync | registry.ironbank.mil/ztacore/trust-bundle-sync | distroless-fips | ☐ |
| 13 | policy-evidence-collector | ghcr.io/ztacore/policy-evidence-collector | registry.ironbank.mil/ztacore/policy-evidence-collector | distroless-fips | ☐ |
| 14 | ztactl | ghcr.io/ztacore/ztactl | registry.ironbank.mil/ztacore/ztactl | distroless-fips | ☐ |
| 15 | cert-manager | ghcr.io/ztacore/cert-manager | registry.ironbank.mil/ztacore/cert-manager | UBI 9 FIPS | ☐ |
| 16 | cert-manager-cainjector | ghcr.io/ztacore/cert-manager-cainjector | registry.ironbank.mil/ztacore/cert-manager-cainjector | UBI 9 FIPS | ☐ |
| 17 | cert-manager-webhook | ghcr.io/ztacore/cert-manager-webhook | registry.ironbank.mil/ztacore/cert-manager-webhook | UBI 9 FIPS | ☐ |
| 18 | external-secrets | ghcr.io/ztacore/external-secrets | registry.ironbank.mil/ztacore/external-secrets | UBI 9 FIPS | ☐ |
| 19 | external-secrets-webhook | ghcr.io/ztacore/external-secrets-webhook | registry.ironbank.mil/ztacore/external-secrets-webhook | UBI 9 FIPS | ☐ |
| 20 | external-secrets-cert-controller | ghcr.io/ztacore/external-secrets-cert-controller | registry.ironbank.mil/ztacore/external-secrets-cert-controller | UBI 9 FIPS | ☐ |
| ... | [27 more subchart images] | ... | ... | ... | ☐ |

> **Action:** Complete full inventory in `docs/operations/ironbank-image-inventory.xlsx`

### 1.3 Helm Chart Hardening

| Check | Requirement | Status | Evidence |
|-------|-------------|--------|----------|
| **Values Schema** | `values.schema.json` generated for all 200+ parameters | ☐ | Schema file |
| **IB Values File** | `values-ironbank.yaml` with IB registry, FIPS, resource limits | ☐ | Values file |
| **Dependency Pinning** | All subcharts pinned to IB-available versions | ☐ | Chart.lock |
| **Security Contexts** | All pods: non-root, read-only rootfs, dropped caps, seccomp | ☐ | PodTemplate specs |
| **Network Policies** | Default-deny + explicit allow for all components | ☐ | CiliumNetworkPolicy CRs |
| **RBAC** | Least-privilege ClusterRoles/Roles; no cluster-admin | ☐ | RBAC manifests |
| **Resource Limits** | CPU/memory requests/limits on all containers | ☐ | Values file |
| **Affinity/Tolerations** | Node affinity for control plane; tolerations for system nodes | ☐ | Values file |
| **Pod Disruption Budgets** | PDBs for all stateful components (SPIRE, operators) | ☐ | PDB manifests |
| **Service Monitors** | Prometheus ServiceMonitors for all components | ☐ | ServiceMonitor CRs |

---

## Phase 2: Compliance Evidence Package

### 2.1 STIG Compliance Scan

| STIG | Version | Tool | Output | Status |
|------|---------|------|--------|--------|
| **Kubernetes** | v1r12 | kube-bench + Checkov | SARIF + HTML | ☐ |
| **Container** | v1r8 | Trivy + Hadolint | SARIF + HTML | ☐ |
| **Network (Cilium)** | Custom | Checkov | SARIF | ☐ |
| **SPIRE** | Custom | Checkov | SARIF | ☐ |

**Required Artifacts:**
- [ ] `dist/compliance/stig-kubernetes-sarif.json`
- [ ] `dist/compliance/stig-kubernetes-report.html`
- [ ] `dist/compliance/stig-container-sarif.json`
- [ ] `dist/compliance/stig-container-report.html`
- [ ] `dist/compliance/stig-network-sarif.json`
- [ ] `dist/compliance/stig-spire-sarif.json`
- [ ] `dist/compliance/stig-summary.xlsx` (consolidated findings)

### 2.2 OSCAL Evidence Generation

| Artifact | Tool | Format | Status |
|----------|------|--------|--------|
| **Component Definition** | `ztactl evidence` | OSCAL 1.1.3 JSON | ☐ |
| **NIST 800-53 Mappings** | PolicyEvidenceCollector | YAML (component → control) | ☐ |
| **POA&M** | PolicyEvidenceCollector | OSCAL POA&M JSON + Excel | ☐ |
| **SSP Template** | Manual | OSCAL SSP JSON | ☐ |
| **Control Coverage Matrix** | Manual | Excel (control → component → status) | ☐ |

**Required Artifacts:**
- [ ] `dist/evidence/oscal-component-definition.json`
- [ ] `dist/evidence/nist-800-53-mappings.yaml`
- [ ] `dist/evidence/poam.json`
- [ ] `dist/evidence/poam.xlsx`
- [ ] `dist/evidence/ssp-template.json`
- [ ] `dist/evidence/control-coverage-matrix.xlsx`

### 2.3 Control Coverage Target (Minimum for Submission)

| Control Family | Controls Covered | Target |
|----------------|------------------|--------|
| **SC** (System Protection) | SC-7, SC-7(3), SC-7(4), SC-7(5), SC-8, SC-8(1), SC-13, SC-23 | 8/8 |
| **IA** (Identity & Auth) | IA-2, IA-2(1), IA-2(2), IA-2(8), IA-3, IA-5, IA-5(2) | 7/7 |
| **AC** (Access Control) | AC-1, AC-2, AC-3, AC-3(7), AC-3(10), AC-4, AC-4(8), AC-4(21), AC-6, AC-16, AC-16(1), AC-21 | 12/12 |
| **CM** (Config Mgmt) | CM-2, CM-2(2), CM-3, CM-6, CM-6(1), CM-8, CM-11 | 7/7 |
| **AU** (Audit) | AU-2, AU-3, AU-6, AU-12 | 4/4 |
| **SI** (Integrity) | SI-4, SI-4(1), SI-7 | 3/3 |
| **TOTAL** | | **41/41** |

> **Note:** Full coverage matrix in `dist/evidence/control-coverage-matrix.xlsx`

---

## Phase 3: Documentation Package

### 3.1 Required Documentation

| Document | Location | Status |
|----------|----------|--------|
| **README.md** | `charts/ztacore/README.md` | ☐ |
| **Values Reference** | `charts/ztacore/VALUES.md` (auto-generated) | ☐ |
| **Values Schema** | `charts/ztacore/values.schema.json` | ☐ |
| **Upgrade Guide** | `docs/operations/upgrade-procedure.md` | ☐ |
| **Installation Guide** | `docs/operations/ironbank-install.md` | ☐ |
| **Configuration Guide** | `docs/operations/ironbank-config.md` | ☐ |
| **Troubleshooting** | `docs/operations/cilium-policy-troubleshooting.md` + others | ☐ |
| **Security Hardening** | `docs/operations/ironbank-hardening.md` | ☐ |
| **Air-Gap Deployment** | `docs/operations/air-gap-deployment.md` | ☐ |
| **FIPS Deployment** | `docs/operations/fips-deployment-guide.md` | ☐ |
| **Evidence Generation** | `docs/operations/evidence-generation.md` | ☐ |
| **License** | `LICENSE` (Apache 2.0) | ☐ |

### 3.2 Iron Bank Specific Values (`values-ironbank.yaml`)

```yaml
# Iron Bank Specific Values for ZTA Core Distro
global:
  imageRegistry: "registry.ironbank.mil"
  imagePullSecrets:
    - name: ironbank-pull-secret
  fips:
    enabled: true
    mode: "strict"
  classification:
    default: "CUI"
    labels:
      - "CUI"
      - "SECRET"
      - "TOP_SECRET"
  trustDomain: "ironbank.example.mil"

# SPIRE - FIPS mode, IB images
spire:
  server:
    image:
      repository: "registry.ironbank.mil/ztacore/spire-server"
      tag: "0.13.0-fips"
    fips:
      enabled: true
  agent:
    image:
      repository: "registry.ironbank.mil/ztacore/spire-agent"
      tag: "0.13.0-fips"
    fips:
      enabled: true

# Cilium - FIPS, IB images, encryption
cilium:
  image:
    repository: "registry.ironbank.mil/ztacore/cilium"
    tag: "1.20.5-fips"
  operator:
    image:
      repository: "registry.ironbank.mil/ztacore/cilium-operator"
      tag: "1.20.5-fips"
  encryption:
    enabled: true
    type: "wireguard"
  fips:
    enabled: true

# Gatekeeper - IB images
gatekeeper:
  image:
    repository: "registry.ironbank.mil/ztacore/gatekeeper-controller"
    tag: "3.23.1-fips"
  audit:
    image:
      repository: "registry.ironbank.mil/ztacore/gatekeeper-audit"
      tag: "3.23.1-fips"
  webhook:
    image:
      repository: "registry.ironbank.mil/ztacore/gatekeeper-webhook"
      tag: "3.23.1-fips"

# Cedar - IB images
cedar:
  sidecar:
    image:
      repository: "registry.ironbank.mil/ztacore/cedar-sidecar"
      tag: "0.1.0-fips"

# Operators - IB images
classificationLabeler:
  image:
    repository: "registry.ironbank.mil/ztacore/classification-labeler"
    tag: "0.1.0-fips"

trustBundleSync:
  image:
    repository: "registry.ironbank.mil/ztacore/trust-bundle-sync"
    tag: "0.1.0-fips"

policyEvidenceCollector:
  image:
    repository: "registry.ironbank.mil/ztacore/policy-evidence-collector"
    tag: "0.1.0-fips"

# Cert-Manager - IB images
cert-manager:
  image:
    repository: "registry.ironbank.mil/ztacore/cert-manager"
    tag: "v1.21.3-fips"
  cainjector:
    image:
      repository: "registry.ironbank.mil/ztacore/cert-manager-cainjector"
      tag: "v1.21.3-fips"
  webhook:
    image:
      repository: "registry.ironbank.mil/ztacore/cert-manager-webhook"
      tag: "v1.21.3-fips"

# External Secrets - IB images
external-secrets:
  image:
    repository: "registry.ironbank.mil/ztacore/external-secrets"
    tag: "2.15.0-fips"
  webhook:
    image:
      repository: "registry.ironbank.mil/ztacore/external-secrets-webhook"
      tag: "2.15.0-fips"
  certController:
    image:
      repository: "registry.ironbank.mil/ztacore/external-secrets-cert-controller"
      tag: "2.15.0-fips"

# Resource defaults for IB environments
resources:
  limits:
    cpu: "2000m"
    memory: "4Gi"
  requests:
    cpu: "500m"
    memory: "1Gi"

# Monitoring
monitoring:
  enabled: true
  serviceMonitor:
    enabled: true
    interval: "30s"
```

---

## Phase 4: Submission Process

### 4.1 Iron Bank Portal Submission

| Step | Action | Owner | Timeline |
|------|--------|-------|----------|
| 1 | Create Iron Bank account (if not existing) | PM | Week 1 |
| 2 | Request publisher access for `ztacore` namespace | PM | Week 1 |
| 3 | Upload Helm chart (`ztacore-0.2.0.tgz`) | DevOps | Week 2 |
| 4 | Upload `values-ironbank.yaml` | DevOps | Week 2 |
| 5 | Upload SBOMs (all images) | DevOps | Week 2 |
| 6 | Upload Cosign signatures | DevOps | Week 2 |
| 7 | Upload OSCAL evidence package | Compliance | Week 2 |
| 8 | Upload STIG scan reports | SecEng | Week 2 |
| 9 | Upload documentation bundle | TechWriter | Week 2 |
| 10 | Submit for review | PM | Week 3 |

### 4.2 Typical Review Cycle (2-3 Rounds)

| Round | Typical Findings | Response Time |
|-------|------------------|---------------|
| **Round 1** | Image base mismatches, missing security contexts, RBAC over-privileged | 1 week |
| **Round 2** | STIG findings (medium), missing network policies, resource limits | 1 week |
| **Round 3** | Documentation gaps, values schema issues, signature verification | 3 days |

**Total Target: 4-6 weeks from submission to approval**

### 4.3 Post-Approval Maintenance

| Activity | Frequency | Owner | Automation |
|----------|-----------|-------|------------|
| **Image Sync** | On every release tag | DevOps | GitHub Action → IB webhook |
| **STIG Re-scan** | Monthly | SecEng | Scheduled GitHub Action |
| **OSCAL Refresh** | On policy change | Compliance | PolicyEvidenceCollector webhook |
| **Vulnerability Scan** | Daily | SecEng | Trivy scheduled scan |
| **Dependency Update** | Weekly | DevOps | Renovate PRs |
| **Documentation Sync** | Per release | TechWriter | Release checklist |

---

## Phase 5: Automation (GitHub Actions)

> **Current automation:** `.github/workflows/ironbank.yaml` validates the
> rendered Iron Bank values on every release and on manual dispatch. Registry
> push, signing, scanning, SBOM generation, and submission packaging jobs are
> gated by the repository variable `IRONBANK_ENABLED=true` and require the
> `IB_USERNAME` / `IB_PASSWORD` secrets. Until those are provisioned, the
> validation job runs and the external-registry jobs are skipped.

### 5.1 Iron Bank Sync Workflow (`.github/workflows/ironbank-sync.yml`)

```yaml
name: Iron Bank Sync
on:
  push:
    tags:
      - 'v*'
  workflow_dispatch:

jobs:
  build-and-sync:
    runs-on: ubuntu-latest
    permissions:
      id-token: write  # For cosign keyless
      contents: read
      packages: write
    steps:
      - name: Checkout
        uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.23'

      - name: Set up cosign
        uses: sigstore/cosign-installer@v3

      - name: Build all images (multi-arch)
        run: make build-images-multiarch

      - name: Generate SBOMs
        run: make generate-sboms

      - name: Sign images with cosign (keyless)
        run: make sign-images

      - name: Build Helm chart
        run: make package-helm

      - name: Sign Helm chart
        run: cosign sign-blob --blob charts/ztacore/ztacore-${VERSION}.tgz

      - name: Generate OSCAL evidence
        run: make generate-evidence

      - name: Run STIG scan
        run: make stig-scan

      - name: Push to Iron Bank
        if: github.event_name == 'push' && startsWith(github.ref, 'refs/tags/v')
        env:
          IB_REGISTRY: registry.ironbank.mil
          IB_NAMESPACE: ztacore
        run: |
          # Push images
          make push-images-ib
          # Push Helm chart
          make push-helm-ib
          # Push SBOMs
          make push-sboms-ib
          # Push signatures
          make push-signatures-ib
          # Push evidence
          make push-evidence-ib

      - name: Verify Iron Bank sync
        run: make verify-ib-sync
```

### 5.2 Required Secrets (GitHub Repository Settings)

| Secret | Description | Source |
|--------|-------------|--------|
| `IB_REGISTRY_TOKEN` | Iron Bank registry push token | IB Portal |
| `IB_NAMESPACE` | Iron Bank namespace (e.g., `ztacore`) | IB Portal |
| `COSIGN_PASSWORD` | Cosign key password (if using key) | HSM |
| `SLSA_PROVENANCE_KEY` | SLSA signing key | GCP KMS / HSM |

---

## Submission Readiness Scorecard

| Category | Weight | Score (0-100) | Weighted | Status |
|----------|--------|---------------|----------|--------|
| **Image Compliance** | 30% | — | — | ☐ Not Started |
| **Helm Chart Hardening** | 20% | — | — | ☐ Not Started |
| **STIG Compliance** | 20% | — | — | ☐ Not Started |
| **OSCAL Evidence** | 15% | — | — | ☐ Not Started |
| **Documentation** | 10% | — | — | ☐ Not Started |
| **Automation** | 5% | — | — | ☐ Not Started |
| **TOTAL** | 100% | — | — | **Target: >90%** |

---

## Risk Register (Iron Bank Specific)

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| **Base image not on IB approved list** | Medium | High | Pre-validate all 47 images; migrate to UBI 9/distroless early |
| **FIPS images not available for subcharts** | Medium | High | Build FIPS variants for cert-manager, external-secrets, etc. |
| **STIG findings > Medium** | Low | High | Pre-scan; remediate before submission; document risk acceptance |
| **Cosign keyless fails in IB environment** | Low | Medium | Test keyless signing in IB mirror registry first |
| **Subchart version not in IB** | Medium | Medium | Pin to versions already in IB; contribute missing to IB |
| **Review cycle > 6 weeks** | Medium | Medium | Engage IB team early; pre-submission review; dedicated liaison |
| **Documentation gaps found late** | Medium | Low | Complete docs in parallel; peer review before submission |

---

## Success Criteria (Definition of Done)

- [ ] **All 47 images** pushed to `registry.ironbank.mil/ztacore/` with FIPS variants
- [ ] **Helm chart** `ztacore-0.2.0.tgz` installable via `helm pull oci://registry.ironbank.mil/ztacore/ztacore`
- [ ] **Zero CVEs > Medium** in Trivy scan of all IB images
- [ ] **Zero Checkov Critical/High** findings on all charts
- [ ] **kube-score > 9/10** on all charts
- [ ] **OSCAL Component Definition** valid per 1.1.3 schema; covers 41+ NIST controls
- [ ] **STIG reports** (K8s v1r12, Container v1r8) with < 5 High findings (all with mitigations)
- [ ] **Documentation bundle** complete per IB requirements
- [ ] **Automation pipeline** verified: tag push → IB sync in < 30 minutes
- [ ] **Iron Bank status** = "Approved" / "Published"

---

## Contact for Iron Bank Submission

| Role | Name | Email | Phone |
|------|------|-------|-------|
| **Program Manager** | [TBD] | pm@ztacore.io | [TBD] |
| **DevOps Lead** | [TBD] | devops@ztacore.io | [TBD] |
| **Security Engineering** | [TBD] | seceng@ztacore.io | [TBD] |
| **Compliance Lead** | [TBD] | compliance@ztacore.io | [TBD] |

---

**END OF IRON BANK SUBMISSION CHECKLIST**

*Track in GitHub Project: "Iron Bank Submission" — each phase = milestone; each check = issue.*