# ZTA Core Distro — Platform One Big Bang Integration

## Overview

This package enables deployment of ZTA Core Distro on Platform One Big Bang, the DoD's Kubernetes platform for secure software delivery.

## Prerequisites

- Platform One Big Bang cluster (IL4/IL5)
- Helm 3.x
- kubectl access to the cluster

## Installation

### Via Big Bang

Add to your Big Bang `values.yaml`:

```yaml
packages:
  ztacore:
    enabled: true
    git:
      repo: https://github.com/ztacore-distro/ztacore-distro
      branch: main
      path: bigbang/ztacore
```

### Manual Helm Install

```bash
helm install ztacore ./bigbang/ztacore -f bigbang/ztacore/values.yaml
```

## Components

| Component | Description |
|-----------|-------------|
| SPIRE | Workload identity and mTLS |
| Cilium | eBPF microsegmentation |
| OPA Gatekeeper | Admission control |
| Cedar Evaluator | Runtime ABAC |
| Classification Labeler | DoD classification labeling |
| SPIRE Trust Bundle Sync | Cross-cluster federation |
| Policy Evidence Collector | OSCAL/STIG evidence generation |

## Iron Bank

ZTA Core Distro images are built for Iron Bank (registry1.dso.mil). Use `values-ironbank.yaml` overlay for Iron Bank hardened deployments.

## FIPS 140-3

FIPS builds available via `GOFIPS140=v1.26.0`. Use `values-fips.yaml` overlay.

## Compliance

- STIG Kubernetes v1r12
- NIST 800-53 Rev 5
- OSCAL 1.1.3
- DoD ZTA Reference Architecture v2.0
