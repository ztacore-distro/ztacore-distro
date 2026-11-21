# Cilium Policy Troubleshooting Runbook

## Purpose
Troubleshoot Cilium network policy issues including microsegmentation, encryption, and connectivity problems.

## Symptoms


-   Pod-to-pod connectivity fails


-   Cilium NetworkPolicy not enforced


-   WireGuard encryption not established


-   Hubble metrics missing

## Diagnostic Steps

### Step 1: Check Cilium Status

```Bash
Cilium status
Cilium status --verbose
kubectl get pods -n kube-system -l k8s-app=Cilium

```text

### Step 2: Check Cilium NetworkPolicies

```Bash
kubectl get ciliumnetworkpolicies -A
kubectl get ciliumclusterwidenetworkpolicies -A
kubectl describe ciliumnetworkpolicy <name> -n <namespace>

```text

### Step 3: Check Endpoint Status

```Bash
Cilium endpoint list
Cilium endpoint get <endpoint-id>

```text

### Step 4: Test Connectivity

```Bash
Cilium policy trace --src-k8s-pod <namespace>:<pod> --dst-k8s-pod <namespace>:<pod>

```text

### Step 5: Check WireGuard Encryption

```Bash
Cilium status | grep -i WireGuard
Cilium encrypt status

```text

### Step 6: Check Hubble

```Bash
Cilium hubble status
Cilium hubble observe

```text

## Common Issues and Fixes

| Issue | Symptom | Fix |

| ------- | --------- | ----- |

| Policy not enforced | Traffic allowed despite deny rule | Check policy selectors, endpoint labels |

| WireGuard not encrypting | `WireGuard: disabled` | Check encryption config, node keys |

| Endpoint not managed | Endpoint not in Cilium endpoint list | Check CNI installation, pod restart |

| Hubble no metrics | No Hubble metrics in Prometheus | Check Hubble relay, metrics config |

| DNS resolution fails | Pods can't resolve names | Check allow-dns NetworkPolicy |

## Quick Fixes

### Temporarily Allow All Traffic (Emergency)

```Bash

# Remove restrictive policies temporarily
kubectl delete ciliumnetworkpolicy default-deny-all -n kube-system

# Re-apply after investigation
kubectl apply -f Cilium/network-policies/

```text

### Flush Cilium State

```Bash
Cilium endpoint delete --all
Cilium policy delete --all

```text

## Verification


-   [ ] Cilium status healthy


-   [ ] NetworkPolicies applied


-   [ ] Test connectivity between namespaces


-   [ ] WireGuard encryption active


-   [ ] Hubble metrics flowing

## References


-   Cilium Documentation: <https://docs.Cilium.io/>


-   Cilium Network Policy: <https://docs.Cilium.io/en/stable/policy/>


-   WireGuard: <https://www.WireGuard.com/>
