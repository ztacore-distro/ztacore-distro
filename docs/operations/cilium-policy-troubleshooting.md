# Cilium Policy Troubleshooting Runbook

## Purpose
Troubleshoot Cilium network policy issues including microsegmentation, encryption, and connectivity problems.

## Symptoms
- Pod-to-pod connectivity fails
- Cilium NetworkPolicy not enforced
- WireGuard encryption not established
- Hubble metrics missing

## Diagnostic Steps

### Step 1: Check Cilium Status
```bash
cilium status
cilium status --verbose
kubectl get pods -n kube-system -l k8s-app=cilium
```

### Step 2: Check Cilium NetworkPolicies
```bash
kubectl get ciliumnetworkpolicies -A
kubectl get ciliumclusterwidenetworkpolicies -A
kubectl describe ciliumnetworkpolicy <name> -n <namespace>
```

### Step 3: Check Endpoint Status
```bash
cilium endpoint list
cilium endpoint get <endpoint-id>
```

### Step 4: Test Connectivity
```bash
cilium policy trace --src-k8s-pod <namespace>:<pod> --dst-k8s-pod <namespace>:<pod>
```

### Step 5: Check WireGuard Encryption
```bash
cilium status | grep -i wireguard
cilium encrypt status
```

### Step 6: Check Hubble
```bash
cilium hubble status
cilium hubble observe
```

## Common Issues and Fixes

| Issue | Symptom | Fix |
|-------|---------|-----|
| Policy not enforced | Traffic allowed despite deny rule | Check policy selectors, endpoint labels |
| WireGuard not encrypting | `wireguard: disabled` | Check encryption config, node keys |
| Endpoint not managed | Endpoint not in cilium endpoint list | Check CNI installation, pod restart |
| Hubble no metrics | No Hubble metrics in Prometheus | Check Hubble relay, metrics config |
| DNS resolution fails | Pods can't resolve names | Check allow-dns NetworkPolicy |

## Quick Fixes

### Temporarily Allow All Traffic (Emergency)
```bash
# Remove restrictive policies temporarily
kubectl delete ciliumnetworkpolicy default-deny-all -n kube-system
# Re-apply after investigation
kubectl apply -f cilium/network-policies/
```

### Flush Cilium State
```bash
cilium endpoint delete --all
cilium policy delete --all
```

## Verification
- [ ] Cilium status healthy
- [ ] NetworkPolicies applied
- [ ] Test connectivity between namespaces
- [ ] WireGuard encryption active
- [ ] Hubble metrics flowing

## References
- Cilium Documentation: https://docs.cilium.io/
- Cilium Network Policy: https://docs.cilium.io/en/stable/policy/
- WireGuard: https://www.wireguard.com/