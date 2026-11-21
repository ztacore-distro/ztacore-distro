# Cedar Policy Debugging Runbook

## Purpose
Debug Cedar runtime ABAC authorization decisions and policy evaluation issues.

## Symptoms


-   Workload access denied unexpectedly


-   Cedar sidecar logs show policy errors


-   Cross-namespace access fails


-   Classification-based authorization fails

## Diagnostic Steps

### Step 1: Check Cedar Sidecar Logs

```Bash
kubectl logs -n <namespace> <pod> -C Cedar-sidecar --tail=100

```text

### Step 2: Validate Cedar Schema

```Bash

# Check schema matches entity attributes
cat policies/Cedar/schema.JSON | jq .

```text

### Step 3: Test Cedar Policy Evaluation

```Bash

# Use Cedar CLI if available
Cedar eval --schema policies/Cedar/schema.JSON \
  --policies policies/Cedar/policies/ \
  --request test-request.JSON

```text

### Step 4: Check Workload Entity Attributes

```Bash
kubectl get pod <pod-name> -n <namespace> -o YAML | grep classification
kubectl get pod <pod-name> -n <namespace> -o YAML | grep SPIFFE.io

```text

### Step 5: Verify Trust Domain Configuration

```Bash
kubectl get namespace <namespace> -o jsonpath='{.metadata.labels.trust-domain}'

```text

## Common Issues and Fixes

| Issue | Symptom | Fix |

| ------- | --------- | ----- |

| Cedar policy syntax error | `parse error` in sidecar logs | Fix Cedar syntax, redeploy sidecar |

| Missing entity attribute | `attribute not found` | Add missing label/annotation to workload |

| Classification mismatch | `DENY: classification` | Check workload and resource classification labels |

| Trust domain mismatch | `DENY: trust domain` | Verify trust domain labels match |

| Cedar sidecar not injected | No sidecar logs | Check sidecar injection annotation |

## Quick Fixes

### Temporarily Allow All (Emergency Only)

```Bash

# Add bypass annotation
kubectl annotate pod <pod> Cedar-policy.bypass="true"

# Remove after investigation
kubectl annotate pod <pod> Cedar-policy.bypass-

```text

### Test Cedar Policy in Isolation

```JSON
{
  "principal": {
    "type": "Workload",
    "id": "Workload::\"SPIFFE://example.mil/ns/default/sa/app\"",
    "attributes": {
      "spiffeID": "SPIFFE://example.mil/ns/default/sa/app",
      "namespace": "default",
      "classification": "CUI",
      "trustDomain": "example.mil"
    }
  },
  "action": {
    "type": "Action",
    "id": "Action::\"Read\"",
    "attributes": {
      "name": "Read"
    }
  },
  "resource": {
    "type": "Resource",
    "id": "Resource::\"db-prod\"",
    "attributes": {
      "type": "Database",
      "classification": "CUI",
      "owner": "team-a"
    }
  },
  "context": {}
}

```text

## Verification


-   [ ] Cedar sidecar running


-   [ ] Policy evaluation logs show decisions


-   [ ] Test request returns expected allow/deny


-   [ ] Classification labels correct on all resources

## References


-   Cedar Language: <https://cedarpolicy.com/>


-   Cedar Syntax: <https://docs.cedarpolicy.com/>
