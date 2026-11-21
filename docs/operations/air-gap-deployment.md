# Air-Gap Deployment Runbook

## Purpose
Deploy ZTA core Distro in air-gapped (no internet) environments including DoD IL4/IL5 classified networks.

## Prerequisites


-   Air-gap bundle (`ZTA core-airgap-v0.1.0.tar`)


-   Target cluster with kubernetes 1.28+


-   Container registry access (local registry or image mirror)


-   `kubectl`, `Helm`, `oras`, `cosign` CLI tools


-   Administrative access to target cluster

## Bundle Contents

```text

ZTA core-airgap-v0.1.0.tar
├── images/
│   ├── classification-labeler.tar
│   ├── SPIRE-trust-bundle-sync.tar
│   ├── policy-evidence-collector.tar
│   └── ztactl.tar
├── charts/
│   └── ZTA core-0.1.0.tgz
├── values-ironbank.YAML
├── sboms/
├── signatures/
├── compliance/
│   ├── STIG/
│   └── OSCAL/
└── manifest.YAML

```text

## Deployment Steps

### Step 1: Extract Air-Gap Bundle

```Bash
tar xzf ZTA core-airgap-v0.1.0.tar
cd ZTA core-airgap-v0.1.0

```text

### Step 2: Verify Signatures

```Bash

# Verify cosign signatures on all images
cosign verify --key <public-key> classification-labeler.tar
cosign verify --key <public-key> SPIRE-trust-bundle-sync.tar
cosign verify --key <public-key> policy-evidence-collector.tar
cosign verify --key <public-key> ztactl.tar

```text

### Step 3: Load Container Images

```Bash

# Load images into local container registry
for tar in images/*.tar; do
  Docker load -i "$tar"
done

# Tag for local registry
Docker tag classification-labeler:latest <local-registry>/classification-labeler:0.1.0
Docker push <local-registry>/classification-labeler:0.1.0

# Repeat for all images...

```text

### Step 4: Install Helm Chart

```Bash

# Update image registry in values
Helm dependency update charts/ZTA core

Helm install ZTA core charts/ZTA core -n ZTA core --create-namespace \
  --values values-ironbank.YAML \
  --set global.imageRegistry=<local-registry> \
  --set global.ironBank=true \
  --wait --timeout=300s

```text

### Step 5: Configure SPIRE

```Bash

# Apply SPIRE configuration
kubectl apply -f SPIRE/config/
kubectl apply -f SPIRE/trust-domain/

# Wait for SPIRE to be ready
kubectl wait --for=condition=ready pod -l app=SPIRE-server -n ZTA core --timeout=120s

```text

### Step 6: Verify Deployment

```Bash
kubectl get pods -n ZTA core
Bash compliance/STIG/scan.sh
kubectl get configmap policy-evidence -n ZTA core

```text

### Step 7: Generate OSCAL Evidence

```Bash
kubectl get configmap policy-evidence -n ZTA core -o jsonpath='{.data.component-definition\.JSON}' > dist/evidence.JSON

```text

## Post-Deployment

### Configure Monitoring


-   Deploy Hubble UI for network observability


-   Configure Prometheus scraping


-   Set up alerting for Gatekeeper violations

### Configure Compliance


-   Schedule daily STIG scans


-   Configure OSCAL evidence collection


-   Update POA&M with any findings

## Troubleshooting

| Issue | Fix |

| ------- | ----- |

| Image pull fails | Check local registry credentials, image tags |

| Helm chart fails | Check values, dependencies, CRD installation |

| SPIRE not ready | Check CA keys, database connectivity, network policies |

| mTLS fails | Check WireGuard keys, SPIFFE IDs, network policies |

| Gatekeeper denies all | Check constraint templates, Rego syntax |

## References


-   ORAS: <https://oras.land/>


-   Cosign: <https://docs.sigstore.dev/>


-   DoD Iron Bank: <https://ironbank.dso.mil/>


-   Air-gap kubernetes: <https://kubernetes.io/docs/setup/production-environment/container-runtimes/>
