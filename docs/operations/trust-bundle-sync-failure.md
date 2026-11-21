# SPIRE Trust Bundle Sync Failure Runbook

## Purpose
Troubleshoot and resolve Trust Bundle Sync operator failures that prevent cross-cluster SPIRE trust federation.

## Symptoms
- Cross-cluster mTLS fails between workloads
- `TrustBundleSync` status shows `Healthy: false`
- SPIRE server logs show bundle fetch errors
- Target cluster cannot validate source cluster certificates

## Prerequisites
- `kubectl` access to both source and target clusters
- SPIRE server endpoints accessible between clusters
- `ztactl` CLI or direct `kubectl` access

## Diagnostic Steps

### Step 1: Check TrustBundleSync Status
```bash
kubectl get trustbundlesyncs -A
kubectl describe trustbundlesync <name> -n ztacore-system
```

### Step 2: Check Operator Logs
```bash
kubectl logs -n ztacore-system deploy/spire-trust-bundle-sync --tail=100
```

### Step 3: Verify SPIRE Bundle Endpoint
```bash
# From target cluster, test connectivity to source SPIRE
kubectl run test-curl --image=curlimages/curl -i --rm --restart=Never -- \
  curl -v https://spire-server.source-mil:8081/bundle
```

### Step 4: Check Kubeconfig Secrets
```bash
kubectl get secret -n ztacore-system | grep kubeconfig
kubectl describe secret <source-kubeconfig-secret> -n ztacore-system
```

### Step 5: Verify Trust Domain Configuration
```bash
kubectl get trustdomain <domain> -n ztacore-system -o yaml
```

## Common Issues and Fixes

| Issue | Symptom | Fix |
|-------|---------|-----|
| Network connectivity | `connection refused`/`timeout` | Check network policies, firewall rules, service exposure |
| Invalid kubeconfig | `invalid configuration` | Recreate kubeconfig secret with correct context |
| Expired cert | `x509: certificate expired` | Rotate SPIRE CA (see spire-ca-rotation.md) |
| Trust domain mismatch | `trust domain mismatch` | Ensure source/target trust domains match CRD spec |
| RBAC permissions | `forbidden` | Check service account permissions for bundle endpoint |

## Remediation

### Restart Trust Bundle Sync Operator
```bash
kubectl rollout restart deploy/spire-trust-bundle-sync -n ztacore-system
```

### Manually Sync Bundle
```bash
# Fetch from source
kubectl exec -n spire spire-server-0 -- \
  cat /run/spire/data/bundle.json > /tmp/bundle.json

# Apply to target
kubectl create configmap spire-trust-bundle-source \
  --from-file=bundle.json=/tmp/bundle.json \
  -n spire --dry-run=client -o yaml | \
  kubectl apply -f -
```

### Update TrustBundleSync CR
```yaml
apiVersion: ztacore.io/v1alpha1
kind: TrustBundleSync
metadata:
  name: nipr-to-sipr
  namespace: ztacore-system
spec:
  sourceCluster: nipr-kubeconfig
  targetCluster: sipr-kubeconfig
  trustDomain: sipr.example.mil
  syncInterval: 5m
```

## Verification
- [ ] TrustBundleSync status shows `Healthy: true`
- [ ] Cross-cluster mTLS test succeeds
- [ ] No errors in operator logs
- [ ] Trust bundle ConfigMap updated in target cluster

## Escalation
If unresolved after 4 hours, escalate to Platform Team and Security Team.

## References
- SPIRE Federation: https://spiffe.io/docs/latest/spire/architecture/
- SPIRE Bundle Endpoint: https://spiffe.io/docs/latest/spire/api/