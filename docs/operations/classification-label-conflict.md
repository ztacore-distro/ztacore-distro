# Classification Label Conflict Runbook

## Purpose
Resolve classification label conflicts where a resource has a classification label that conflicts with its namespace.

## Symptoms


-   Classification Labeler webhook rejects resource creation/update


-   `admission webhook` error with classification mismatch


-   Pod stuck in Pending state


-   Gatekeeper denies resource due to classification conflict

## Diagnostic Steps

### Step 1: Identify Conflicting Resources

```Bash
kubectl get pods -A --show-labels | grep classification
kubectl get namespace <namespace> -o jsonpath='{.metadata.labels.classification}'
kubectl get pod <pod> -n <namespace> -o jsonpath='{.metadata.labels.classification}'

```text

### Step 2: Check ClassificationPolicy

```Bash
kubectl get classificationpolicies -A -o YAML
kubectl describe classificationpolicy <name> -n <namespace>

```text

### Step 3: Check Webhook Logs

```Bash
kubectl logs -n ZTA core-system deploy/classification-labeler --tail=100

```text

## Common Conflicts

| Scenario | Conflict | Resolution |

| ---------- | ---------- | ------------ |

| SECRET pod in CUI namespace | Pod classification > namespace | Move pod to SECRET namespace or downgrade pod |

| CUI pod in SECRET namespace | Pod classification < namespace | Upgrade pod to SECRET or move to CUI namespace |

| No classification label on resource | Missing label | Add classification label matching namespace |

| Invalid classification value | Not CUI/SECRET/TS | Use valid classification value |

## Resolution Procedure

### Option 1: Move Resource to Correct Namespace

```Bash
kubectl label namespace target-ns classification=SECRET
kubectl label pod <pod> -n old-ns classification-
kubectl label pod <pod> -n old-ns classification=SECRET
kubectl label pod <pod> -n old-ns namespace-
kubectl label pod <pod> -n old-ns app.kubernetes.io/managed-by-

```text

### Option 2: Change Namespace Classification (Caution!)

```Bash

# Only if all resources in namespace can be reclassified
kubectl label namespace <ns> classification=SECRET --overwrite

# Update all resources in namespace
kubectl get pods -n <ns> -o JSON | \
  jq '.items[].metadata.labels.classification = "SECRET"' | \
  kubectl apply -f -

```text

### Option 3: Update ClassificationPolicy

```Bash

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

```text

## Prevention


-   Enforce classification labels at namespace creation via Gatekeeper


-   Use Classification Labeler operator to auto-apply labels


-   Document classification requirements in team runbooks


-   Train developers on classification labeling requirements

## Verification


-   [ ] No classification conflicts in webhook logs


-   [ ] All resources have valid classification labels


-   [ ] Pods can be created and scheduled


-   [ ] Gatekeeper allows compliant resources

## References


-   DoD ZTA RA v2.0, Data Pillar


-   NIST SP 800-53 Rev 5, AC-3, AC-4
