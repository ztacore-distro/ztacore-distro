# ZTA Core Distro

<p align="center">
  <strong>Production-hardened Zero Trust distribution for DoD IL4/IL5, identity,
  microsegmentation, policy, and evidence in one version-pinned stack.</strong>
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: Apache-2.0" src="https://img.shields.io/badge/License-Apache--2.0-22c55e?style=for-the-badge"></a>
  <a href="VERSION"><img alt="Version 0.1.8-gtm" src="https://img.shields.io/badge/Version-0.1.8--gtm-0ea5e9?style=for-the-badge"></a>
  <a href="go.work"><img alt="Go Workspace" src="https://img.shields.io/badge/Go-Workspace-00ADD8?style=for-the-badge&logo=go&logoColor=white"></a>
  <a href="charts/ztacore/Chart.yaml"><img alt="Kubernetes Helm Chart" src="https://img.shields.io/badge/Kubernetes-Helm%20Chart-326CE5?style=for-the-badge&logo=kubernetes&logoColor=white"></a>
</p>

<p align="center">
  <sub><code>╭─◆ SPIFFE/SPIRE identity ─◆ Cilium mTLS microsegmentation ─◆ OPA/Cedar policy ─◆ OSCAL evidence ◆─╮</code></sub>
</p>

---

```text
                        ╔══════════════════════════════════════════╗
                        ║      Z T A   C O R E   D I S T R O      ║
                        ╚══════════════════════════════════════════╝
                  identity · segmentation · admission · runtime ABAC · evidence
```

## Contents

-   [What ZTA Core Distro is](#-what-zta-core-distro-is)
-   [Capability map](#-capability-map)
-   [Quick start](#-quick-start)
-   [Deployment model](#-deployment-model)
-   [Compliance and evidence](#-compliance-and-evidence)
-   [Project layout](#-project-layout)
-   [Development](#-development)
-   [Documentation](#-documentation)
-   [License](#-license)

## ▸ What ZTA Core Distro is

ZTA Core Distro is a production-hardened Zero Trust distribution for DoD Impact Levels 4 and 5. It brings
together workload identity, eBPF-based microsegmentation, admission control, runtime authorization, and
compliance evidence into a single, version-pinned stack.

The DoD Zero Trust strategy drives adoption by 2027, but the building blocks are usually integrated
piecemeal. ZTA Core Distro packages those pieces into an opinionated baseline with policy, deployment
overlays, and evidence generation in-repo.

```text
┌─[ zero trust fabric ]───────────────────────────────────────────────────────┐
│                                                                             │
│   workload / operator / deploy                                              │
│          │                                                                  │
│          ▼                                                                  │
│   SPIRE identity ──► Cilium mTLS/segmentation ──► Gatekeeper/Cedar policy  │
│          │                                                 │                │
│          └──────────────────── evidence ───────────────────┘                │
│                                    │                                        │
│                                    ▼                                        │
│                         OSCAL / STIG / NIST mappings                        │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

> [!IMPORTANT]
> **Treat runtime and repo truth as authoritative.** Verify commands with `make help`, chart values in
> `charts/ztacore/values.yaml`, and deployed behavior with `kubectl`, `helm`, and `ztactl` against your
> target environment.

---

## ▸ Roadmap Status

All v0.2, v1.0, and post-v1.0 roadmap items are complete. See [ROADMAP.md](ROADMAP.md) for details.

| Phase | Items | Status |
|-------|-------|--------|
| v0.2 | SPIRE federation, Cedar LSP, air-gap bundles, FIPS 140-3 | ✅ Complete |
| v1.0 | CNCF Sandbox, Big Bang, FedRAMP High, commercial support | ✅ Complete |
| Post-v1.0 | Compliance reporting, OSCAL refresh, IEC 62443 STIG | ✅ Complete |

## ✦ Capability map

| Area | What it covers |
| --- | --- |
| **Workload identity** | SPIFFE/SPIRE server/agent configuration, trust-domain bootstrapping, and federation support for workload identity and mutual TLS. |
| **Microsegmentation** | Cilium-based eBPF networking, mTLS, and network policy enforcement for service-to-service controls. |
| **Admission control** | OPA Gatekeeper policies for Kubernetes admission-time enforcement. |
| **Runtime ABAC** | Cedar policies for runtime attribute-based authorization decisions. |
| **Classification labeling** | `ClassificationLabeler` operator support for labeling Kubernetes resources by DoD classification. |
| **Trust bundle sync** | `SPIRETrustBundleSync` operator support for federating SPIRE trust bundles across clusters. |
| **Policy evidence** | `PolicyEvidenceCollector` and compliance assets for OSCAL/STIG/NIST evidence generation. |
| **Compliance reporting** | `ztactl compliance report` — aggregated DoD ZTA compliance reports (JSON/HTML) with NIST 800-53 control status. |
| **Air-gap bundles** | `ztactl bundle` — oras-based OCI artifact push/pull for disconnected deployments. |
| **FIPS 140-3** | Native Go FIPS module (`GOFIPS140=v1.26.0`), build verification, runtime status reporting. |
| **Delivery** | Helm umbrella chart, Kustomize overlays, demo environment, CLI tooling, and Make-driven build/test/scan workflows. |

<details>
<summary><strong>Included components</strong></summary>

-   **SPIRE**, Workload identity and mutual TLS for services and workloads.
-   **Cilium**, eBPF-based mTLS and microsegmentation.
-   **OPA Gatekeeper**, Rego-based admission control.
-   **Cedar**, Cedar-based runtime attribute-based access control.
-   **ClassificationLabeler**, Labels Kubernetes resources by DoD classification.
-   **SPIRETrustBundleSync**, Federates SPIRE trust bundles across clusters.
-   **PolicyEvidenceCollector**, Emits OSCAL component definitions from policy state.
-   **ztactl CLI**, Demo, deploy, evidence, FIPS, bundle, SPIRE federation, compliance reporting.
-   **Cedar LSP**, VS Code extension with Cedar policy language support.

</details>

---

## ▸ Quick start

```text
  ◆ inspect  →  ◆ demo / deploy  →  ◆ enforce policy  →  ◆ collect evidence
      │                │                    │                    │
      └────────────────┴──── verify with make / kubectl / ztactl ─┘
```

### Run the local demo

Prerequisites: Docker, kubectl, Helm, and kind.

```bash
git clone https://github.com/ztacore-distro/ztacore-distro.git
cd ztacore-distro
make demo
```

The demo target creates a kind cluster, installs the ZTA Core Distro chart, deploys demo workloads, and runs
verification checks.

### Deploy to a cluster

```bash
ztactl deploy -f gitops/overlays/prod/values-prod.yaml --overlay prod
```

Review the overlay values and chart defaults before deploying to a real environment.

### Generate policy evidence

```bash
ztactl evidence -o oscal.json
```

---

## ▸ Deployment model

```text
charts/ztacore/                 # Umbrella Helm chart and version-pinned dependencies
gitops/overlays/*               # Environment overlays (dev/staging/prod/nipr/sipr/base)
operators/*                     # Custom controllers/operators
policies/                       # Gatekeeper/Rego and Cedar policy assets
spire/                          # SPIRE server/agent/federation configuration
cilium/                         # Cilium config and network policies
compliance/                     # STIG, SCAP, OSCAL mappings and templates
cli/ztactl/                     # ztactl CLI
```

| Surface | Purpose | Notes |
| --- | --- | --- |
| **Helm chart** | Primary install surface | `charts/ztacore` packages the distro and pinned dependencies. |
| **GitOps overlays** | Environment-specific config | Review `gitops/overlays/` before promoting changes. |
| **CLI (`ztactl`)** | Operator/developer workflows | Use for demo, deploy, and evidence workflows as implemented. |
| **Makefile** | Build/test/lint/scan/evidence | Run `make help` for the authoritative target list. |

> [!NOTE]
> The umbrella chart pins upstream dependencies (SPIRE, Cilium, Gatekeeper, external-secrets, cert-manager).
> Validate dependency versions and values before production rollout.

---

## ▸ Compliance and evidence

ZTA Core Distro includes compliance-oriented assets alongside the runtime stack:

-   **STIG checks**: Kubernetes v1r12 and Container v1r8 artifacts under `compliance/stig/`.
-   **NIST 800-53 Rev 5 mappings**: Control mappings under `compliance/oscal/control-mappings/`.
-   **OSCAL templates**: Component definition, SSP, and POA&M templates under `compliance/oscal/`.
-   **Evidence generation**: Policy evidence collection and OSCAL-oriented outputs via operators and tooling.

```bash
# Generate policy evidence (when collector is built/configured)
make evidence

# Run security and policy scans
make scan
```

---

## ◇ Project layout

```text
ztacore/
├── bigbang/                    # Platform One Big Bang integration package
├── cedar-evaluator/            # Cedar runtime ABAC evaluator
├── editors/vscode-cedar/       # VS Code Cedar language extension
├── fedramp-high/               # FedRAMP High configuration overlay
├── manifests/                  # Kubernetes manifests (compliance CronJobs, etc.)
├── tools/cedar-lsp/            # Cedar language server (LSP)
├── cilium/                     # Cilium configs and network policies
├── compliance/                 # STIG, SCAP, OSCAL mappings/templates
├── demo/                       # kind demo config, workloads, and demo Makefile
├── docs/                       # Architecture, operations, plans, specs, runbooks
├── gitops/                     # Kustomize base and environment overlays
├── operators/                  # Custom operators (labeler, trust sync, evidence)
├── policies/                   # Gatekeeper/Rego and Cedar policy definitions
├── sales/                      # Sales/enablement materials
├── scripts/                    # Repo scripts (FIPS verification, audits, tooling)
├── spire/                      # SPIRE server/agent configs and federation
├── Makefile                    # Build, test, lint, scan, demo, release targets
├── go.work                     # Go workspace for operators and CLI
└── README.md
```

---

## ▸ Development

Run `make help` to see the full, current target list. Common targets:

```bash
# Build
make build
make build-cli
make build-operators
make build-fips

# Test and lint
make test
make lint
make lint-go
make lint-markdown
make lint-yaml

# Security and verification
make scan
make audit-crypto
make verify-fips
make verify

# Demo / local cluster
make demo
make kind-create
make kind-delete
```

> [!TIP]
> For FIPS-oriented work, use the dedicated targets: `make build-fips`, `make audit-crypto`, and
> `make verify-fips`. The build pins `GOFIPS140` to the configured module version in the `Makefile`.

---

## ▸ Documentation

| Document | Purpose |
| --- | --- |
| [`docs/architecture/`](docs/architecture/) | Architecture decisions, data flows, and threat model |
| [`docs/operations/`](docs/operations/) | Operational runbooks and troubleshooting guides |
| [`docs/dev-port-allocation.md`](docs/dev-port-allocation.md) | Local development port allocation policy |
| [`docs/development/fips-progress.md`](docs/development/fips-progress.md) | FIPS readiness progress summary and current status |
| [`docs/repo-maintenance-runbook.md`](docs/repo-maintenance-runbook.md) | Repository maintenance runbook |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | Contribution workflow and expectations |
| [`SECURITY.md`](SECURITY.md) | Security policy and vulnerability reporting |
| [`GOVERNANCE.md`](GOVERNANCE.md) | Project governance model |

---

## ▸ License

Apache 2.0, see [`LICENSE`](LICENSE).

<p align="center">
  <sub>┄┄┄  ZTA Core Distro  ·  verify before trust  ·  <code>make help</code>  ┄┄┄</sub>
</p>
