# Cedar Policy Debugging Runbook

## Purpose
Debug Cedar runtime ABAC authorization decisions and policy evaluation issues.

## Symptoms
- Workload access denied unexpectedly
- Cedar sidecar logs show policy errors
- Cross-namespace access fails
- Classification-based authorization fails

## Diagnostic Steps

### Step 1: Check Cedar Sidecar Logs
```bash
kubectl logs -n <namespace> <pod> -c cedar-sidecar --tail=100
```

### Step 2: Validate Cedar Schema
```bash
# Check schema matches entity attributes
cat policies/cedar/schema.json | jq .
```

### Step 3: Test Cedar Policy Evaluation
```bash
# Use cedar CLI if available
cedar eval --schema policies/cedar/schema.json \
  --policies policies/cedar/policies/ \
  --request test-request.json
```

### Step 4: Check Workload Entity Attributes
```bash
kubectl get pod <pod-name> -n <namespace> -o yaml | grep classification
kubectl get pod <pod-name> -n <namespace> -o yaml | grep spiffe.io
```

### Step 5: Verify Trust Domain Configuration
```bash
kubectl get namespace <namespace> -o jsonpath='{.metadata.labels.trust-domain}'
```

## Common Issues and Fixes

| Issue | Symptom | Fix |
|-------|---------|-----|
| Cedar policy syntax error | `parse error` in sidecar logs | Fix Cedar syntax, redeploy sidecar |
| Missing entity attribute | `attribute not found` | Add missing label/annotation to workload |
| Classification mismatch | `DENY: classification` | Check workload and resource classification labels |
| Trust domain mismatch | `DENY: trust domain` | Verify trust domain labels match |
| Cedar sidecar not injected | No sidecar logs | Check sidecar injection annotation |

## Quick Fixes

### Temporarily Allow All (Emergency Only)
```bash
# Add bypass annotation
kubectl annotate pod <pod> cedar-policy.bypass="true"
# Remove after investigation
kubectl annotate pod <pod> cedar-policy.bypass-
```

### Test Cedar Policy in Isolation
```json
{
  "principal": {
    "type": "Workload",
    "id": "Workload::\"spiffe://example.mil/ns/default/sa/app\"",
    "attributes": {
      "spiffeID": "spiffe://example.mil/ns/default/sa/app",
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
```

## Verification
- [ ] Cedar sidecar running
- [ ] Policy evaluation logs show decisions
- [ ] Test request returns expected allow/deny
- [ ] Classification labels correct on all resources

## References
- Cedar Language: https://cedarpolicy.com/
- Cedar Syntax: https://docs.cedarpolicy.com/