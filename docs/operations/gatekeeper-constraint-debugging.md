# Gatekeeper Constraint Debugging Runbook

## Purpose
Debug Gatekeeper admission control policy violations and constraint template issues.

## Symptoms
- Pod creation blocked by Gatekeeper
- `forbidden` or `admission webhook` errors
- Constraint violations in audit logs
- Gatekeeper pod not ready

## Diagnostic Steps

### Step 1: Check Gatekeeper Status
```bash
kubectl get pods -n gatekeeper-system
kubectl get constrainttemplates
kubectl get constraints -A
```

### Step 2: Check Gatekeeper Logs
```bash
kubectl logs -n gatekeeper-system deploy/gatekeeper-controller-manager --tail=100
kubectl logs -n gatekeeper-system deploy/gatekeeper-audit --tail=100
```

### Step 3: Test Constraint Template
```bash
# Create test resource that should be blocked
kubectl apply -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: test-privileged
  namespace: default
spec:
  containers:
  - name: test
    image: busybox
    securityContext:
      privileged: true
EOF
# Expected: Admission denied by Gatekeeper
```

### Step 4: Validate Rego Policy
```bash
opa eval --data policies/rego/policies/noprivileged.rego \
  --input test-input.json \
  'data.ztacore.noprivileged.deny'
```

### Step 5: Check Constraint Parameters
```bash
kubectl get noprivileged.ztacore.io -A -o yaml
```

## Common Issues and Fixes

| Issue | Symptom | Fix |
|-------|---------|-----|
| Constraint template syntax error | Gatekeeper pod crash looping | Fix Rego syntax, redeploy template |
| Constraint not matching resources | Violations not detected | Check constraint `match` section |
| Webhook timeout | `admission webhook timed out` | Increase Gatekeeper resources |
| Audit violations not logged | Missing audit events | Check audit interval config |
| Conflicting constraints | Unexpected denials | Review all active constraints |

## Quick Fixes

### Temporarily Disable a Constraint
```bash
kubannotate constraint <name> <annotation-key>="true"
# Or delete the constraint
kubectl delete constraint <name> -n <namespace>
```

### Update Constraint Template
```bash
kubectl apply -f policies/rego/templates/no_privileged.yaml
kubectl rollout restart deploy/gatekeeper-controller-manager -n gatekeeper-system
```

## Verification
- [ ] Gatekeeper pods running
- [ ] Test privileged pod blocked
- [ ] No errors in controller logs
- [ ] Constraint templates applied

## References
- Gatekeeper Documentation: https://openpolicyagent.org/docs/latest/
- Rego Policy Language: https://www.openpolicyagent.org/docs/latest/policy-language/