# Classification Label Conflict Runbook

## Purpose
Resolve classification label conflicts where a resource has a classification label that conflicts with its namespace.

## Symptoms
- Classification Labeler webhook rejects resource creation/update
- `admission webhook` error with classification mismatch
- Pod stuck in Pending state
- Gatekeeper denies resource due to classification conflict

## Diagnostic Steps

### Step 1: Identify Conflicting Resources
```bash
kubectl get pods -A --show-labels | grep classification
kubectl get namespace <namespace> -o jsonpath='{.metadata.labels.classification}'
kubectl get pod <pod> -n <namespace> -o jsonpath='{.metadata.labels.classification}'
```

### Step 2: Check ClassificationPolicy
```bash
kubectl get classificationpolicies -A -o yaml
kubectl describe classificationpolicy <name> -n <namespace>
```

### Step 3: Check Webhook Logs
```bash
kubectl logs -n ztacore-system deploy/classification-labeler --tail=100
```

## Common Conflicts

| Scenario | Conflict | Resolution |
|----------|----------|------------|
| SECRET pod in CUI namespace | Pod classification > namespace | Move pod to SECRET namespace or downgrade pod |
| CUI pod in SECRET namespace | Pod classification < namespace | Upgrade pod to SECRET or move to CUI namespace |
| No classification label on resource | Missing label | Add classification label matching namespace |
| Invalid classification value | Not CUI/SECRET/TS | Use valid classification value |

## Resolution Procedure

### Option 1: Move Resource to Correct Namespace
```bash
kubectl label namespace target-ns classification=SECRET
kubectl label pod <pod> -n old-ns classification-
kubectl label pod <pod> -n old-ns classification=SECRET
kubectl label pod <pod> -n old-ns namespace-
kubectl label pod <pod> -n old-ns app.kubernetes.io/managed-by-
```

### Option 2: Change Namespace Classification (Caution!)
```bash
# Only if all resources in namespace can be reclassified
kubectl label namespace <ns> classification=SECRET --overwrite
# Update all resources in namespace
kubectl get pods -n <ns> -o json | \
  jq '.items[].metadata.labels.classification = "SECRET"' | \
  kubectl apply -f -
```

### Option 3: Update ClassificationPolicy
```bash
# Add namespace selector to include target namespace
kubectl patch classificationpolicy <name> -n <namespace> --type merge -p '{
  "spec": {
    "namespaceSelectors": [
      {
        "matchLabels": {
          "classification": "SECRET"
        }
      }
    ]
  }
}'
```

## Prevention
- Enforce classification labels at namespace creation via Gatekeeper
- Use Classification Labeler operator to auto-apply labels
- Document classification requirements in team runbooks
- Train developers on classification labeling requirements

## Verification
- [ ] No classification conflicts in webhook logs
- [ ] All resources have valid classification labels
- [ ] Pods can be created and scheduled
- [ ] Gatekeeper allows compliant resources

## References
- DoD ZTA RA v2.0, Data Pillar
- NIST SP 800-53 Rev 5, AC-3, AC-4