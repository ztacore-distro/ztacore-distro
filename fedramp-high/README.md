# ZTA Core Distro — FedRAMP High Package

## Overview

This package provides a FedRAMP High configuration overlay and compliance documentation for ZTA Core Distro. FedRAMP High requires NIST SP 800-53 Rev 5 security controls at the High baseline.

## NIST 800-53 Rev 5 High Baseline Controls

### Access Control (AC)
- **AC-2** Account Management — SPIRE workload identity, Gatekeeper admission
- **AC-3** Access Enforcement — Cedar runtime ABAC, Cilium network policies
- **AC-4** Information Flow Enforcement — Cilium microsegmentation, classification labels
- **AC-6** Least Privilege — Cedar deny-by-default, minimal RBAC
- **AC-17** Remote Access — mTLS via SPIRE, WireGuard encryption

### Audit and Accountability (AU)
- **AU-2** Event Logging — Operator audit logs, Hubble observability
- **AU-3** Content of Audit Records — Structured logging with timestamps, identities
- **AU-6** Audit Review/Analysis — Metabase dashboards, Grafana
- **AU-9** Protection of Audit Information — Immutable audit trails
- **AU-12** Audit Generation — Automated evidence collection

### Configuration Management (CM)
- **CM-2** Baseline Configuration — GitOps via Argo CD, Helm charts
- **CM-6** Configuration Settings — STIG-compliant settings, values overlays
- **CM-7** Least Functionality — Minimal base images (UBI micro/distroless)
- **CM-8** System Component Inventory — SBOM generation (Syft)

### Identification and Authentication (IA)
- **IA-2** Identification and Authentication — SPIFFE/SPIRE X.509-SVIDs
- **IA-5** Authenticator Management — Cert-Manager, SPIRE CA rotation
- **IA-9** Service Identification — SPIFFE IDs for all workloads

### System and Communications Protection (SC)
- **SC-7** Boundary Protection — Cilium network policies, default deny
- **SC-8** Transmission Confidentiality — WireGuard encryption, mTLS
- **SC-12** Cryptographic Key Establishment — SPIRE CA, HSM support
- **SC-13** Cryptographic Protection — FIPS 140-3 (GOFIPS140=v1.26.0)
- **SC-17** PKI Certificates — Cert-Manager, SPIRE
- **SC-28** Protection of Information at Rest — AES-256-GCM encryption

### System and Information Integrity (SI)
- **SI-2** Flaw Remediation — Renovate, automated patching
- **SI-3** Malicious Code Protection — Falco (planned), image scanning
- **SI-4** Information System Monitoring — Hubble, Prometheus, Grafana
- **SI-7** Software/Firmware Integrity — SLSA L3, cosign signing, SBOM

### Contingency Planning (CP)
- **CP-9** System Backup — etcd backup, SPIRE bundle backup
- **CP-10** System Recovery — GitOps reconciliation, automated restore

### Risk Assessment (RA)
- **RA-5** Vulnerability Scanning — Trivy, Grype, STIG scans

### Security Assessment (CA)
- **CA-2** Security Assessments — STIG scans, compliance validation
- **CA-7** Continuous Monitoring — OSCAL evidence, PolicyEvidenceCollector

## Usage

```bash
# Install with FedRAMP High overlay
helm install ztacore ./charts/ztacore \
  -f charts/ztacore/values.yaml \
  -f fedramp-high/values-fedramp-high.yaml

# Generate OSCAL evidence for continuous monitoring
ztactl evidence generate --output dist/fedramp-evidence.json
```

## OSCAL Integration

The PolicyEvidenceCollector operator generates OSCAL component definitions automatically from deployed policies. For FedRAMP High, ensure:

1. `operators.policyEvidenceCollector.oscal.enabled: true`
2. Evidence refresh interval set to 1 hour (CA-7 continuous monitoring)
3. Output format: JSON (OSCAL 1.1.3)

## FIPS 140-3

FedRAMP High requires FIPS 140-3 validated cryptography. Build with:

```bash
make build-fips
# Verify: go version -m bin/fips/ztactl | grep GOFIPS140
# Expected: build  GOFIPS140=v1.26.0
```

## Iron Bank

Use Iron Bank hardened images for FedRAMP High deployments:

```bash
helm install ztacore ./charts/ztacore \
  -f charts/ztacore/values.yaml \
  -f charts/ztacore/values-ironbank.yaml \
  -f fedramp-high/values-fedramp-high.yaml
```
