# SPIRE CA Rotation Runbook

## Purpose
Rotate SPIRE CA keys and certificates to maintain security posture and comply with key rotation policies.

## When to Run


-   Annually (scheduled rotation)


-   After suspected CA key compromise


-   Before certificate expiration (365 days default)


-   After security incident involving SPIRE infrastructure

## Prerequisites


-   `kubectl` access to target cluster


-   SPIRE server admin credentials


-   Backup of current CA keys


-   New CA key pair generated (EC_P384)

## Procedure

### Step 1: Backup Current CA

```Bash
kubectl exec -n SPIRE SPIRE-server-0 -- \
  tar czf /tmp/SPIRE-CA-backup-$(date +%Y%m%d).tar.gz /run/SPIRE/data

kubectl cp SPIRE/SPIRE-server-0:/tmp/SPIRE-CA-backup-$(date +%Ym%d).tar.gz ./SPIRE-CA-backup.tar.gz

```text

### Step 2: Generate New CA Key

```Bash

# Generate new EC_P384 CA key
openssl ecparam -genkey -name secp384r1 -out new-CA-key.pem
openssl req -new -x509 -key new-CA-key.pem -out new-CA-cert.pem -days 365 -subj "/CN=SPIRE-CA"

```text

### Step 3: Update SPIRE Server Config
Edit `SPIRE/config/server.conf`:

```hcl
ca_key_type = "EC_P384"
ca_ttl = "365d"

```text

### Step 4: Restart SPIRE Server (Rolling)

```Bash
kubectl rollout restart sts/SPIRE-server -n SPIRE
kubectl rollout status sts/SPIRE-server -n SPIRE --timeout=300s

```text

### Step 5: Verify New CA

```Bash
kubectl exec -n SPIRE SPIRE-server-0 -- \
  SPIRE-server entry show -socketPath /run/SPIRE/sockets/server.sock

# Verify new certificates are issued
kubectl logs -n SPIRE SPIRE-server-0 | grep -i "certificate\|CA\|key"

```text

### Step 6: Update Trust Bundles (Federated Clusters)
If using Trust Bundle Sync operator, bundles will sync automatically. Otherwise:

```Bash
kubectl get configmap SPIRE-trust-bundle-example-mil -n SPIRE -o YAML

# Copy to target clusters
kubectl apply -f trust-bundle.YAML -n SPIRE --cluster sipr

```text

### Step 7: Verify Workload Re-registration

```Bash

# Check that workloads get new SVIDs
kubectl exec -n SPIRE SPIRE-agent-0 -- \
  SPIRE-agent api fetch x509 -socketPath /run/SPIRE/sockets/agent.sock

```text

## Rollback

```Bash
kubectl rollout undo sts/SPIRE-server -n SPIRE

# Restore CA from backup
kubectl cp SPIRE-CA-backup.tar.gz SPIRE/SPIRE-server-0:/tmp/
kubectl exec -n SPIRE SPIRE-server-0 -- \
  tar xzf /tmp/SPIRE-CA-backup.tar.gz -C /run/SPIRE/data
kubectl rollout restart sts/SPIRE-server -n SPIRE

```text

## Verification


-   [ ] New CA key in use


-   [ ] Workloads receive new SVIDs


-   [ ] mTLS connections succeed


-   [ ] Trust bundles synced to federated clusters


-   [ ] No SPIRE errors in logs

## References


-   SPIRE CA Rotation: <https://SPIFFE.io/docs/latest/SPIRE/operations/ca_rotation/>


-   DoD ZTA RA v2.0, ICAM Pillar
