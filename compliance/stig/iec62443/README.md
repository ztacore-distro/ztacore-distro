# IEC 62443 STIG Coverage for OT Workloads

## Overview

This directory contains STIG mappings and compliance checks for OT (Operational Technology) workloads under IEC 62443. These extend the existing Kubernetes and Container STIG profiles to cover industrial control systems (ICS) and OT environments.

## IEC 62443 Security Levels

| Level | Description | ZTA Core Support |
|-------|-------------|------------------|
| SL-1 | Protection against casual/coincidental violation | ✅ Baseline |
| SL-2 | Protection against intentional violation (low resources) | ✅ Standard |
| SL-3 | Protection against sophisticated attack (moderate resources) | ✅ Enhanced |
| SL-4 | Protection against state-sponsored attack (high resources) | ⚠️ Partial |

## IEC 62443 Foundational Requirements (FR)

### FR 1: Identification and Authentication Control (IAC)
- **IAC-1** Identification — SPIFFE/SPIRE workload identity for OT devices
- **IAC-2** Authentication — mTLS via Cilium WireGuard
- **IAC-3** Account Management — SPIRE registration entries for OT workloads
- **IAC-4** Identifier Management — Unique SPIFFE IDs per OT device

### FR 2: Use Control (UC)
- **UC-1** Authorization Enforcement — Cedar ABAC for OT access decisions
- **UC-2** Wireless Use Control — Cilium network policies for OT networks

### FR 3: System Integrity (SI)
- **SI-1** Communication Integrity — WireGuard encryption, mTLS
- **SI-2** Malicious Code Protection — Image scanning, STIG compliance
- **SI-3** Security Functionality Verification — FIPS 140-3, compliance reporting

### FR 4: Data Confidentiality (DC)
- **DC-1** Information Confidentiality — AES-256-GCM, WireGuard
- **DC-2** Information Persistence — Encrypted storage, secure deletion

### FR 5: Restricted Data Flow (RDF)
- **RDF-1** Network Segmentation — Cilium microsegmentation for OT zones
- **RDF-2** Zone Boundary Protection — Network policies per IEC 62443 zones

### FR 6: Timely Response to Events (TRE)
- **TRE-1** Audit Log Accessibility — Centralized logging, Hubble
- **TRE-2** Continuous Monitoring — Prometheus, Grafana, OSCAL evidence

### FR 7: Resource Availability (RA)
- **RA-1** Denial of Service Protection — Rate limiting, resource quotas
- **RA-2** Resource Management — Kubernetes resource limits, QoS

## OT-Specific STIG Checks

### Zone/Conduit Model (IEC 62443-3-2)
- OT zones defined as Kubernetes namespaces
- Conduits enforced via Cilium NetworkPolicy
- Zone boundary monitoring via Hubble

### Safety Instrumented Systems (SIS)
- SIS workloads isolated in dedicated namespaces
- Read-only access enforced via Cedar policies
- Emergency shutdown procedures documented

## Usage

```bash
# Run IEC 62443 compliance scan
bash compliance/stig/scan.sh --profile iec62443

# Generate OSCAL evidence for OT workloads
ztactl evidence generate --output dist/ot-evidence.json --namespace ot-systems
```
