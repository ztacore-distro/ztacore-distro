# FIPS Runtime Validation Runbook

## Purpose

Validate FIPS 140-3 build, deployment, and runtime observations for ZTA Core-owned components and collect best-effort evidence for upstream dependencies. This runbook produces machine-readable evidence artifacts; it does **not** constitute FIPS 140-3 certification of the complete system. For the end-to-end operator path across build, host configuration, deployment, and evidence, see the [FIPS deployment guide](fips-deployment-guide.md).

## Scope

Owned components:

- `cli/ztactl`
- `operators/classification-labeler`
- `operators/policy-evidence-collector`
- `operators/spire-trust-bundle-sync`

Upstream/dependency components (SPIRE, Cilium, Gatekeeper, cert-manager, ESO, Cedar) are validated as best-effort L1/L2 observations with explicit `not_observed`/`unknown` status when not verifiable.

## Prerequisites

- Go **1.26.12+** (Go Cryptographic Module v1.26.0, CMVP cert #5581)
- `python3`, `bash`, `openssl`
- `kubectl`, `helm`, `kind` for in-cluster smoke
- Docker/Podman for building FIPS images
- Access to a target cluster or ability to create a kind cluster

## Host-Level Configuration (Optional)

For opt-in customer-host kernel and OpenSSL configuration, see [Host-Level FIPS Configuration](fips-host-configuration.md). Run `python3 scripts/fips-host-config-check.py --grub <path> --openssl-config <path> --output dist/fips-host-config-check.json` only against hosts you are authorized to inspect; it is read-only and records configuration observations, never FIPS validation.

## Build and L0/L1 Evidence

Generate build report, image inventory, and evidence report:

```bash
make build-fips
bash scripts/fips-build-report.sh dist/fips-build-report.json
python3 scripts/fips-image-inventory.py --values charts/ztacore/values-fips.yaml --output dist/fips-image-inventory.json
python3 scripts/fips-evidence-report.py \
  --build-report dist/fips-build-report.json \
  --image-inventory dist/fips-image-inventory.json \
  --output dist/fips-evidence.json \
  --profile fips \
  --chart-version "$(helm show chart charts/ztacore | awk '/^version:/{print $2}')"
```

Sprint 3 adds three support reports, merged into `dist/fips-evidence.json` with the repeatable `--runtime-report` flag:

```bash
bash scripts/fips-image-base-check.sh --root . --output dist/fips-image-base-check.json
bash scripts/fips-distroless-check.sh --root . --output dist/fips-distroless-check.json
bash scripts/fips-cedar-report.sh --binary cedar-evaluator/target/debug/cedar-evaluator --manifest cedar-evaluator/Cargo.toml --output dist/fips-cedar-report.json
python3 scripts/fips-evidence-report.py \
  --build-report dist/fips-build-report.json \
  --image-inventory dist/fips-image-inventory.json \
  --output dist/fips-evidence.json \
  --profile fips \
  --chart-version "$(helm show chart charts/ztacore | awk '/^version:/{print $2}')" \
  --runtime-report dist/fips-image-base-check.json \
  --runtime-report dist/fips-distroless-check.json \
  --runtime-report dist/fips-cedar-report.json
```

The image inventory is generated with `python3 scripts/fips-image-inventory.py --values charts/ztacore/values-fips.yaml --config-values charts/ztacore/values.yaml --provenance config/fips-upstream-provenance.json --output dist/fips-image-inventory.json`.

Cilium and Gatekeeper crypto builds are **not** performed in this repository. Their configuration (for example `cilium.encryption`) and the entries in `config/fips-upstream-provenance.json` are recorded as config/provenance observations only; editing the provenance registry does not certify any component, and FIPS capability stays `unknown` until a vetted vendor attestation is supplied.

Or use Make targets:

```bash
make fips-evidence-report
```

## Deploy FIPS Profile (kind smoke)

```bash
kind create cluster --name ztacore-fips --config demo/kind-config.yaml
# build/load FIPS images as needed, then:
helm dependency update charts/ztacore
helm upgrade --install ztacore charts/ztacore \
  -n ztacore-system --create-namespace \
  -f charts/ztacore/values-fips.yaml \
  --wait --timeout 10m
```

Do not set `GODEBUG=fips140=on` or `GODEBUG=fips140=only` in production manifests. `fips140=only` is test-only and may crash on non-approved crypto.

## Runtime Smoke (L2)

Run the runtime smoke check against owned operator pods:

```bash
bash scripts/fips-runtime-smoke.sh \
  --mode observe \
  --output dist/fips-runtime-smoke.json \
  --namespace ztacore-system \
  --expected-version v1.26.0
```

Use `--mode strict` to fail on any `fail` status. Use `observe` for best-effort collection.

## TLS/Cipher Probes

Probe explicit TLS endpoints with the codified FIPS allowlist (TLS 1.2/1.3 + approved AES-GCM/ECDHE suites):

```bash
# Direct endpoint
bash scripts/fips-tls-probe.sh --host 127.0.0.1 --port 8443 --output dist/fips-tls-probe.json

# In-cluster service via kubectl port-forward
bash scripts/fips-tls-probe.sh --component spire-server --port-forward spire/spire-server:8081 --output dist/fips-tls-probe-spire.json
```

Include TLS targets in runtime smoke:

```bash
bash scripts/fips-runtime-smoke.sh \
  --mode observe \
  --output dist/fips-runtime-smoke.json \
  --namespace ztacore-system \
  --expected-version v1.26.0 \
  --tls-target spire-server=pf:spire/spire-server:8081 \
  --tls-target gatekeeper-webhook=pf:gatekeeper-system/gatekeeper-webhook-service:443
```

Or use a targets file:

```bash
bash scripts/fips-runtime-smoke.sh \
  --mode observe \
  --output dist/fips-runtime-smoke.json \
  --namespace ztacore-system \
  --expected-version v1.26.0 \
  --tls-targets-file scripts/fips-upstream-tls-targets.kind-fips
```

`scripts/fips-upstream-tls-targets.kind-fips` contains chart-derived best-effort defaults. Verify service names/ports/namespaces against the deployed release before treating as authoritative.

For upstream component presence checks (best-effort, no owned FIPS marker expected), add `--upstream-component name=namespace[:pod-prefix]`:

```bash
bash scripts/fips-runtime-smoke.sh \
  --mode observe \
  --output dist/fips-runtime-smoke.json \
  --namespace ztacore-system \
  --expected-version v1.26.0 \
  --upstream-component spire-server=spire \
  --upstream-component spire-agent=spire \
  --upstream-component gatekeeper-controller-manager=gatekeeper-system
```

Upstream checks report `not_observed` when pods are not found and `unknown` when present (vendor/provenance/runtime validation still required).

## Upstream SPIRE checks

SPIRE is an upstream dependency and is never marked FIPS-compliant without vetted image provenance/vendor attestation. Two best-effort observations are recorded:

- **`caKeyType` L1 evaluation** (image inventory): SPIRE's CA key type is evaluated at L1 against the FIPS-approved set; a non-approved key type is reported as `fail`, and an unverifiable/absent value is `unknown`/`not_observed` — never `pass`.
- **Workload-API socket probe** (L2): `scripts/fips-spire-svid-probe.sh` checks that a `spire-agent` pod exposes the workload API socket at `/run/spire/sockets/agent.sock` via `kubectl exec ... -- test -S`. Result is `pass` only when the socket is present; otherwise `fail` (present pod, missing socket) or `not_observed` (no agent pod / no kubectl). Output: `dist/fips-spire-svid-probe.json`, merged into `dist/fips-runtime-smoke.json`.

`unknown` and `not_observed` are never upgraded to `pass`; upstream checks remain honest observations.

## Merge Runtime Evidence

Merge runtime smoke/probe results into the evidence report:

```bash
python3 scripts/fips-evidence-report.py \
  --build-report dist/fips-build-report.json \
  --image-inventory dist/fips-image-inventory.json \
  --runtime-report dist/fips-runtime-smoke.json \
  --output dist/fips-evidence.json \
  --profile fips \
  --chart-version "$(helm show chart charts/ztacore | awk '/^version:/{print $2}')"
```

Generate OSCAL component-definition fragment:

```bash
python3 scripts/fips-evidence-to-oscal.py --input dist/fips-evidence.json --output dist/fips-evidence.oscal.json
# or: make fips-evidence-oscal
```

## CI Workflow

`.github/workflows/fips-runtime.yaml` runs manual/nightly kind smoke. Inputs:

- `profile`: `strict` or `observe`
- `tls_target`: comma-separated `[name=]host:port` or `[name=]pf:ns/svc:port`
- `tls_targets_file`: repo path to newline-delimited targets file

Artifacts uploaded: `fips-build-report.json`, `fips-image-inventory.json`, `fips-evidence.json`, `fips-evidence.oscal.json`, `fips-runtime-smoke.json`, `fips-spire-svid-probe.json`, `fips-tls-probe*.json`.

## Interpreting Statuses

| Status | Meaning | Action |
|---|---|---|
| `pass` | Observation matched expected FIPS marker/policy | Record as evidence |
| `fail` | Observation contradicted expected FIPS marker/policy | Investigate; strict mode should fail |
| `unknown` | Incomplete observation (e.g. protocol seen, cipher missing) | Inspect probe output/reason |
| `not_observed` | Tool/endpoint unavailable or no observable data | Do not treat as pass; document observability limit |
| `not_applicable` | Check not relevant for component | Record limitation |

## Limitations

- **Not certification**: Artifacts record build/deploy/runtime observations only. They do not constitute FIPS 140-3 certification of the complete system.

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.

- **Upstream observability**: Upstream services may be unreachable from the probe location, use non-TLS transports, or require auth/mTLS not configured for probing. These must be `not_observed`/`unknown`, never silent pass.
- **Allowlist scope**: TLS allowlist is codified for Go Cryptographic Module / NIST SP 800-52r2-aligned suites; verify against deployment requirements and vendor guidance.
- **Kernel FIPS**: `fips=1` kernel validation is tracked separately (FP-22+). The [FIPS kind cluster readiness runbook](fips-kind-cluster.md) records the host-kernel precondition read-only; kind nodes share the host kernel.
- **GODEBUG**: `GODEBUG=fips140=on` is audit-only; `GODEBUG=fips140=only` is test-only and must never ship.

## Cleanup

```bash
kind delete cluster --name ztacore-fips
```
