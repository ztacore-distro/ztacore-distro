# Air-Gap Deployment Runbook

## Purpose
Deploy ZTA Core Distro in air-gapped (no internet) environments including DoD IL4/IL5 classified networks.

## Prerequisites
- Air-gap bundle (`ztacore-airgap-v0.1.0.tar`)
- Target cluster with Kubernetes 1.28+
- Container registry access (local registry or image mirror)
- `kubectl`, `helm`, `oras`, `cosign` CLI tools
- Administrative access to target cluster

## Bundle Contents

```
ztacore-airgap-v0.1.0.tar
├── images/
│   ├── classification-labeler.tar
│   ├── spire-trust-bundle-sync.tar
│   ├── policy-evidence-collector.tar
│   └── ztactl.tar
├── charts/
│   └── ztacore-0.1.0.tgz
├── values-ironbank.yaml
├── sboms/
├── signatures/
├── compliance/
│   ├── stig/
│   └── oscal/
└── manifest.yaml
```

## Deployment Steps

### Step 1: Extract Air-Gap Bundle
```bash
tar xzf ztacore-airgap-v0.1.0.tar
cd ztacore-airgap-v0.1.0
```

### Step 2: Verify Signatures
```bash
# Verify cosign signatures on all images
cosign verify --key <public-key> classification-labeler.tar
cosign verify --key <public-key> spire-trust-bundle-sync.tar
cosign verify --key <public-key> policy-evidence-collector.tar
cosign verify --key <public-key> ztactl.tar
```

### Step 3: Load Container Images
```bash
# Load images into local container registry
for tar in images/*.tar; do
  docker load -i "$tar"
done

# Tag for local registry
docker tag classification-labeler:latest <local-registry>/classification-labeler:0.1.0
docker push <local-registry>/classification-labeler:0.1.0

# Repeat for all images...
```

### Step 4: Install Helm Chart
```bash
# Update image registry in values
helm dependency update charts/ztacore

helm install ztacore charts/ztacore -n ztacore --create-namespace \
  --values values-ironbank.yaml \
  --set global.imageRegistry=<local-registry> \
  --set global.ironBank=true \
  --wait --timeout=300s
```

### Step 5: Configure SPIRE
```bash
# Apply SPIRE configuration
kubectl apply -f spire/config/
kubectl apply -f spire/trust-domain/

# Wait for SPIRE to be ready
kubectl wait --for=condition=ready pod -l app=spire-server -n ztacore --timeout=120s
```

### Step 6: Verify Deployment
```bash
kubectl get pods -n ztacore
bash compliance/stig/scan.sh
kubectl get configmap policy-evidence -n ztacore
```

### Step 7: Generate OSCAL Evidence
```bash
kubectl get configmap policy-evidence -n ztacore -o jsonpath='{.data.component-definition\.json}' > dist/evidence.json
```

## Post-Deployment

### Configure Monitoring
- Deploy Hubble UI for network observability
- Configure Prometheus scraping
- Set up alerting for Gatekeeper violations

### Configure Compliance
- Schedule daily STIG scans
- Configure OSCAL evidence collection
- Update POA&M with any findings

## Troubleshooting

| Issue | Fix |
|-------|-----|
| Image pull fails | Check local registry credentials, image tags |
| Helm chart fails | Check values, dependencies, CRD installation |
| SPIRE not ready | Check CA keys, database connectivity, network policies |
| mTLS fails | Check WireGuard keys, SPIFFE IDs, network policies |
| Gatekeeper denies all | Check constraint templates, Rego syntax |

## References
- ORAS: https://oras.land/
- Cosign: https://docs.sigstore.dev/
- DoD Iron Bank: https://ironbank.dso.mil/
- Air-gap Kubernetes: https://kubernetes.io/docs/setup/production-environment/container-runtimes/