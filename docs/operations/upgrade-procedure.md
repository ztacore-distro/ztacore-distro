# ZTA core Distro Upgrade Procedure

## Purpose
Upgrade ZTA core Distro components safely with zero-downtime considerations for DoD IL4/IL5 environments.

## Pre-Upgrade Checklist


-   [ ] Review release notes for breaking changes


-   [ ] Backup all SPIRE data and CA keys


-   [ ] Test upgrade in dev/staging cluster first


-   [ ] Schedule maintenance window


-   [ ] Notify stakeholders


-   [ ] Verify rollback plan

## Upgrade Steps

### Step 1: Review Release Notes

```Bash
cat CHANGELOG.md

# Check for:

# - Breaking changes in Helm values

# - CRD schema changes

# - Deprecated APIs

# - New dependencies

```text

### Step 2: Backup SPIRE Data

```Bash
kubectl exec -n SPIRE SPIRE-server-0 -- \
  tar czf /tmp/SPIRE-backup-$(date +%Y%m%d).tar.gz /run/SPIRE/data

kubectl cp SPIRE/SPIRE-server-0:/tmp/SPIRE-backup-$(date +%Y%m%d).tar.gz ./SPIRE-backup.tar.gz

```text

### Step 3: Update Helm Chart Dependencies

```Bash
Helm dependency update charts/ZTA core

```text

### Step 4: Upgrade with Helm

```Bash

# Using Kustomize overlay
kubectl apply -k gitops/overlays/prod/

# Or direct Helm upgrade
Helm upgrade ZTA core charts/ZTA core -n ZTA core \
  --values gitops/overlays/prod/values-prod.YAML \
  --wait --timeout=300s

```text

### Step 5: Verify Component Health

```Bash
kubectl get pods -n ZTA core
kubectl get pods -n Gatekeeper-system
kubectl get pods -n kube-system -l k8s.app=Cilium
kubectl wait --for=condition=ready pod -l app=SPIRE-server -n ZTA core --timeout=120s
kubectl wait --for=condition=ready pod -l app=SPIRE-agent -n ZTA core --timeout=120s

```text

### Step 6: Verify Policies and Constraints

```Bash
kubectl get constrainttemplates
kubectl get constraints -A
kubectl get ciliumnetworkpolicies -A

```text

### Step 7: Run Compliance Scan

```Bash
Bash compliance/STIG/scan.sh

```text

### Step 8: Generate New OSCAL Evidence

```Bash
kubectl get configmap policy-evidence -n ZTA core -o jsonpath='{.data.component-definition\.JSON}' > dist/evidence-post-upgrade.JSON

```text

## Rollback Procedure

If upgrade fails:

```Bash
Helm rollback ZTA core <revision> -n ZTA core
kubectl rollout undo sts/SPIRE-server -n SPIRE
kubectl rollout undo daemonset/Cilium -n kube-system

# Restore SPIRE data from backup if needed

```text

## Version Compatibility

| Component | Min Version | Max Version | Notes |

| ----------- | ------------- | ------------- | ------- |

| SPIRE | 1.7.0 | 1.9.x | EC_P384 support |

| Cilium | 1.14.0 | 1.20.x | eBPF requirements |

| Gatekeeper | 3.14.0 | 3.23.x | Rego v0 compat |

| Cedar | 0.18.0 | 0.20.x | Schema stability |

| kubernetes | 1.28.0 | 1.30.x | DoD-approved |

## References


-   Helm Upgrade: <https://Helm.sh/docs/Helm/helm_upgrade/>


-   SPIRE Upgrade: <https://SPIFFE.io/docs/latest/SPIRE/operations/upgrade/>


-   Cilium Upgrade: <https://docs.Cilium.io/en/stable/operations/upgrade/>
