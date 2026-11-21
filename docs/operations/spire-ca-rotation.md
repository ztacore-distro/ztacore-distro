# SPIRE CA Rotation Runbook

## Purpose
Rotate SPIRE CA keys and certificates to maintain security posture and comply with key rotation policies.

## When to Run
- Annually (scheduled rotation)
- After suspected CA key compromise
- Before certificate expiration (365 days default)
- After security incident involving SPIRE infrastructure

## Prerequisites
- `kubectl` access to target cluster
- SPIRE server admin credentials
- Backup of current CA keys
- New CA key pair generated (EC_P384)

## Procedure

### Step 1: Backup Current CA
```bash
kubectl exec -n spire spire-server-0 -- \
  tar czf /tmp/spire-ca-backup-$(date +%Y%m%d).tar.gz /run/spire/data

kubectl cp spire/spire-server-0:/tmp/spire-ca-backup-$(date +%Ym%d).tar.gz ./spire-ca-backup.tar.gz
```

### Step 2: Generate New CA Key
```bash
# Generate new EC_P384 CA key
openssl ecparam -genkey -name secp384r1 -out new-ca-key.pem
openssl req -new -x509 -key new-ca-key.pem -out new-ca-cert.pem -days 365 -subj "/CN=spire-ca"
```

### Step 3: Update SPIRE Server Config
Edit `spire/config/server.conf`:
```hcl
ca_key_type = "EC_P384"
ca_ttl = "365d"
```

### Step 4: Restart SPIRE Server (Rolling)
```bash
kubectl rollout restart sts/spire-server -n spire
kubectl rollout status sts/spire-server -n spire --timeout=300s
```

### Step 5: Verify New CA
```bash
kubectl exec -n spire spire-server-0 -- \
  spire-server entry show -socketPath /run/spire/sockets/server.sock

# Verify new certificates are issued
kubectl logs -n spire spire-server-0 | grep -i "certificate\|ca\|key"
```

### Step 6: Update Trust Bundles (Federated Clusters)
If using Trust Bundle Sync operator, bundles will sync automatically. Otherwise:
```bash
kubectl get configmap spire-trust-bundle-example-mil -n spire -o yaml
# Copy to target clusters
kubectl apply -f trust-bundle.yaml -n spire --cluster sipr
```

### Step 7: Verify Workload Re-registration
```bash
# Check that workloads get new SVIDs
kubectl exec -n spire spire-agent-0 -- \
  spire-agent api fetch x509 -socketPath /run/spire/sockets/agent.sock
```

## Rollback
```bash
kubectl rollout undo sts/spire-server -n spire
# Restore CA from backup
kubectl cp spire-ca-backup.tar.gz spire/spire-server-0:/tmp/
kubectl exec -n spire spire-server-0 -- \
  tar xzf /tmp/spire-ca-backup.tar.gz -C /run/spire/data
kubectl rollout restart sts/spire-server -n spire
```

## Verification
- [ ] New CA key in use
- [ ] Workloads receive new SVIDs
- [ ] mTLS connections succeed
- [ ] Trust bundles synced to federated clusters
- [ ] No SPIRE errors in logs

## References
- SPIRE CA Rotation: https://spiffe.io/docs/latest/spire/operations/ca_rotation/
- DoD ZTA RA v2.0, ICAM Pillar