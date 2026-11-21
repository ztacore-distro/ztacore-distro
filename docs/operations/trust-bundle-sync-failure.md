# SPIRE Trust Bundle Sync Failure Runbook

## Purpose
Troubleshoot and resolve Trust Bundle Sync operator failures that prevent cross-cluster SPIRE trust federation.

## Symptoms


-   Cross-cluster mTLS fails between workloads


-   `TrustBundleSync` status shows `Healthy: false`


-   SPIRE server logs show bundle fetch errors


-   Target cluster cannot validate source cluster certificates

## Prerequisites


-   `kubectl` access to both source and target clusters


-   SPIRE server endpoints accessible between clusters


-   `ztactl` CLI or direct `kubectl` access

## Diagnostic Steps

### Step 1: Check TrustBundleSync Status

```Bash
kubectl get trustbundlesyncs -A
kubectl describe trustbundlesync <name> -n ZTA core-system

```text

### Step 2: Check Operator Logs

```Bash
kubectl logs -n ZTA core-system deploy/SPIRE-trust-bundle-sync --tail=100

```text

### Step 3: Verify SPIRE Bundle Endpoint

```Bash

# From target cluster, test connectivity to source SPIRE
kubectl run test-curl --image=curlimages/curl -i --rm --restart=Never -- \
  curl -v <https://SPIRE-server.source-mil:8081/bundle>

```text

### Step 4: Check Kubeconfig Secrets

```Bash
kubectl get secret -n ZTA core-system | grep kubeconfig
kubectl describe secret <source-kubeconfig-secret> -n ZTA core-system

```text

### Step 5: Verify Trust Domain Configuration

```Bash
kubectl get trustdomain <domain> -n ZTA core-system -o YAML

```text

## Common Issues and Fixes

| Issue | Symptom | Fix |

| ------- | --------- | ----- |

| Network connectivity | `connection refused`/`timeout` | Check network policies, firewall rules, service exposure |

| Invalid kubeconfig | `invalid configuration` | Recreate kubeconfig secret with correct context |

| Expired cert | `x509: certificate expired` | Rotate SPIRE CA (see SPIRE-CA-rotation.md) |

| Trust domain mismatch | `trust domain mismatch` | Ensure source/target trust domains match CRD spec |

| RBAC permissions | `forbidden` | Check service account permissions for bundle endpoint |

## Remediation

### Restart Trust Bundle Sync Operator

```Bash
kubectl rollout restart deploy/SPIRE-trust-bundle-sync -n ZTA core-system

```text

### Manually Sync Bundle

```Bash

# Fetch from source
kubectl exec -n SPIRE SPIRE-server-0 -- \
  cat /run/SPIRE/data/bundle.JSON > /tmp/bundle.JSON

# Apply to target
kubectl create configmap SPIRE-trust-bundle-source \
  --from-file=bundle.JSON=/tmp/bundle.JSON \
  -n SPIRE --dry-run=client -o YAML | \
  kubectl apply -f -

```text

### Update TrustBundleSync CR

```YAML
apiVersion: ZTA core.io/v1alpha1
kind: TrustBundleSync
metadata:
  name: nipr-to-sipr
  namespace: ZTA core-system
spec:
  sourceCluster: nipr-kubeconfig
  targetCluster: sipr-kubeconfig
  trustDomain: sipr.example.mil
  syncInterval: 5m

```text

## Verification


-   [ ] TrustBundleSync status shows `Healthy: true`


-   [ ] Cross-cluster mTLS test succeeds


-   [ ] No errors in operator logs


-   [ ] Trust bundle ConfigMap updated in target cluster

## Escalation
If unresolved after 4 hours, escalate to Platform Team and Security Team.

## References


-   SPIRE Federation: <https://SPIFFE.io/docs/latest/SPIRE/architecture/>


-   SPIRE Bundle Endpoint: <https://SPIFFE.io/docs/latest/SPIRE/api/>
