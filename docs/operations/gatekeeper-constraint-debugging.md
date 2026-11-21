# Gatekeeper Constraint Debugging Runbook

## Purpose
Debug Gatekeeper admission control policy violations and constraint template issues.

## Symptoms


-   Pod creation blocked by Gatekeeper


-   `forbidden` or `admission webhook` errors


-   Constraint violations in audit logs


-   Gatekeeper pod not ready

## Diagnostic Steps

### Step 1: Check Gatekeeper Status

```Bash
kubectl get pods -n Gatekeeper-system
kubectl get constrainttemplates
kubectl get constraints -A

```text

### Step 2: Check Gatekeeper Logs

```Bash
kubectl logs -n Gatekeeper-system deploy/Gatekeeper-controller-manager --tail=100
kubectl logs -n Gatekeeper-system deploy/Gatekeeper-audit --tail=100

```text

### Step 3: Test Constraint Template

```Bash

# Create test resource that should be blocked
kubectl apply -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: test-privileged
  namespace: default
spec:
  containers:


  -   name: test
    image: busybox
    securityContext:
      privileged: true
EOF

# Expected: Admission denied by Gatekeeper

```text

### Step 4: Validate Rego Policy

```Bash
OPA eval --data policies/rego/policies/noprivileged.rego \
  --input test-input.JSON \
  'data.ZTA core.noprivileged.deny'

```text

### Step 5: Check Constraint Parameters

```Bash
kubectl get noprivileged.ZTA core.io -A -o YAML

```text

## Common Issues and Fixes

| Issue | Symptom | Fix |

| ------- | --------- | ----- |

| Constraint template syntax error | Gatekeeper pod crash looping | Fix Rego syntax, redeploy template |

| Constraint not matching resources | Violations not detected | Check constraint `match` section |

| Webhook timeout | `admission webhook timed out` | Increase Gatekeeper resources |

| Audit violations not logged | Missing audit events | Check audit interval config |

| Conflicting constraints | Unexpected denials | Review all active constraints |

## Quick Fixes

### Temporarily Disable a Constraint

```Bash
kubannotate constraint <name> <annotation-key>="true"

# Or delete the constraint
kubectl delete constraint <name> -n <namespace>

```text

### Update Constraint Template

```Bash
kubectl apply -f policies/rego/templates/no_privileged.YAML
kubectl rollout restart deploy/Gatekeeper-controller-manager -n Gatekeeper-system

```text

## Verification


-   [ ] Gatekeeper pods running


-   [ ] Test privileged pod blocked


-   [ ] No errors in controller logs


-   [ ] Constraint templates applied

## References


-   Gatekeeper Documentation: <https://openpolicyagent.org/docs/latest/>


-   Rego Policy Language: <https://www.openpolicyagent.org/docs/latest/policy-language/>
