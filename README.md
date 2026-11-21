# ZTA Core Distro

Production-hardened Zero Trust distribution for DoD Impact Levels 4 and 5, combining
SPIFFE/SPIRE workload identity, Cilium mTLS microsegmentation, OPA Gatekeeper admission
control, Cedar runtime authorization, and OSCAL policy evidence into one version-pinned
distribution.

## Intent

The DoD must adopt Zero Trust by 2027 under the DoD ZTA Reference Architecture Guidance.
Open source building blocks such as SPIRE, OPA, Cedar, and Cilium already exist, but no
single distribution integrates them into a hardened, STIG-validated stack for Impact
Levels 4 and 5.

## Quickstart

### Run the five-minute demo

Prerequisites: Docker, kubectl, Helm, and kind.

```bash
git clone https://github.com/ztacore-distro/ztacore-distro.git
cd ztacore-distro
make demo
```

### Deploy to a cluster

```bash
ztactl deploy -f values-prod.yaml --overlay prod
```

### Generate policy evidence

```bash
ztactl evidence -o oscal.json
```

## Components

- **SPIRE**: workload identity and mutual TLS for services and workloads.
- **Cilium**: eBPF-based mTLS and microsegmentation.
- **OPA Gatekeeper**: Rego-based admission control.
- **Cedar**: Cedar-based runtime attribute-based access control.
- **ClassificationLabeler**: labels Kubernetes resources by DoD classification.
- **SPIRETrustBundleSync**: federates SPIRE trust bundles across clusters.
- **PolicyEvidenceCollector**: emits OSCAL component definitions from policy state.

## Repository layout

```text
ztacore-distro/
├── charts/ztacore/            # Umbrella Helm chart with version-pinned dependencies
├── operators/                 # Custom operators (labeler, trust bundle sync, evidence)
├── policies/                  # Rego (Gatekeeper) and Cedar (runtime ABAC) policies
├── spire/                     # SPIRE server/agent configs and federation
├── cilium/                    # Cilium network policies and configs
├── demo/                      # kind-based demo environment and workloads
├── compliance/                # STIG, SCAP, and OSCAL compliance automation
├── gitops/                    # Kustomize overlays per environment
├── cli/ztactl/                # ztactl CLI (demo, deploy, evidence)
├── docs/                      # Architecture, operations, and compliance docs
├── Makefile                   # Build, test, lint, scan, demo, release targets
└── go.work                    # Go workspace for operators and CLI
```

## Compliance

The distribution ships STIG Kubernetes v1r12 and STIG Container v1r8 checks, NIST 800-53
Rev 5 control mappings, and OSCAL component definition generation for continuous
authorization evidence.

## Development

Run the full verification pipeline with:

```bash
make verify
```

## License

Apache 2.0
