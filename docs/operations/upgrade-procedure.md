# ZTA Core Distro Upgrade Procedure

## Purpose
Upgrade ZTA Core Distro components safely with zero-downtime considerations for DoD IL4/IL5 environments.

## Pre-Upgrade Checklist
- [ ] Review release notes for breaking changes
- [ ] Backup all SPIRE data and CA keys
- [ ] Test upgrade in dev/staging cluster first
- [ ] Schedule maintenance window
- [ ] Notify stakeholders
- [ ] Verify rollback plan

## Upgrade Steps

### Step 1: Review Release Notes
```bash
cat CHANGELOG.md
# Check for:
# - Breaking changes in Helm values
# - CRD schema changes
# - Deprecated APIs
# - New dependencies
```

### Step 2: Backup SPIRE Data
```bash
kubectl exec -n spire spire-server-0 -- \
  tar czf /tmp/spire-backup-$(date +%Y%m%d).tar.gz /run/spire/data

kubectl cp spire/spire-server-0:/tmp/spire-backup-$(date +%Y%m%d).tar.gz ./spire-backup.tar.gz
```

### Step 3: Update Helm Chart Dependencies
```bash
helm dependency update charts/ztacore
```

### Step 4: Upgrade with Helm
```bash
# Using Kustomize overlay
kubectl apply -k gitops/overlays/prod/

# Or direct Helm upgrade
helm upgrade ztacore charts/ztacore -n ztacore \
  --values gitops/overlays/prod/values-prod.yaml \
  --wait --timeout=300s
```

### Step 5: Verify Component Health
```bash
kubectl get pods -n ztacore
kubectl get pods -n gatekeeper-system
kubectl get pods -n kube-system -l k8s.app=cilium
kubectl wait --for=condition=ready pod -l app=spire-server -n ztacore --timeout=120s
kubectl wait --for=condition=ready pod -l app=spire-agent -n ztacore --timeout=120s
```

### Step 6: Verify Policies and Constraints
```bash
kubectl get constrainttemplates
kubectl get constraints -A
kubectl get ciliumnetworkpolicies -A
```

### Step 7: Run Compliance Scan
```bash
bash compliance/stig/scan.sh
```

### Step 8: Generate New OSCAL Evidence
```bash
kubectl get configmap policy-evidence -n ztacore -o jsonpath='{.data.component-definition\.json}' > dist/evidence-post-upgrade.json
```

## Rollback Procedure

If upgrade fails:
```bash
helm rollback ztacore <revision> -n ztacore
kubectl rollout undo sts/spire-server -n spire
kubectl rollout undo daemonset/cilium -n kube-system
# Restore SPIRE data from backup if needed
```

## Version Compatibility

| Component | Min Version | Max Version | Notes |
|-----------|-------------|-------------|-------|
| SPIRE | 1.7.0 | 1.9.x | EC_P384 support |
| Cilium | 1.14.0 | 1.20.x | eBPF requirements |
| Gatekeeper | 3.14.0 | 3.23.x | Rego v0 compat |
| Cedar | 0.18.0 | 0.20.x | Schema stability |
| Kubernetes | 1.28.0 | 1.30.x | DoD-approved |

## References
- Helm Upgrade: https://helm.sh/docs/helm/helm_upgrade/
- SPIRE Upgrade: https://spiffe.io/docs/latest/spire/operations/upgrade/
- Cilium Upgrade: https://docs.cilium.io/en/stable/operations/upgrade/