# IB-21 Dependency Pinning Audit

**Status:** Draft — 2026-11-23  
**Scope:** `charts/ztacore/Chart.yaml`, `charts/ztacore/Chart.lock`, `charts/ztacore/charts/*.tgz`  
**Acceptance:** All subcharts pinned to IB-available versions; check IB catalog.

## Summary

| Check | Result | Notes |
|---|---|---|
| Subcharts pinned to exact versions in `Chart.yaml` | Pass | 5/5 dependencies have explicit versions |
| `Chart.lock` present and version-consistent | Pass | Versions match `Chart.yaml` |
| `Chart.lock` digest present | Pass | `sha256:a0983dba3870c7cf889b3a4be3535e6aba99b546b88df77f829d163b83f6113a` |
| Vendored chart archives present | Pass | Matching `.tgz` files in `charts/ztacore/charts/` |
| `helm dependency list` status | Pass | All `ok` at audit time |
| Iron Bank catalog availability verified | Blocked | No Iron Bank/catalog access in this environment; verify before submission |

## Dependency Inventory

| Dependency | Version | Repository | Condition | Chart.lock | Vendored archive | IB catalog available |
|---|---|---|---|:---:|:---:|:---:|
| spire | `0.13.0` | `https://spiffe.github.io/helm-charts/` | `spire.enabled` | yes | `spire-0.13.0.tgz` | TBD |
| cilium | `1.20.5` | `https://helm.cilium.io/` | `cilium.enabled` | yes | `cilium-1.20.5.tgz` | TBD |
| gatekeeper | `3.23.1` | `https://open-policy-agent.github.io/gatekeeper/charts` | `gatekeeper.enabled` | yes | `gatekeeper-3.23.1.tgz` | TBD |
| external-secrets | `2.15.0` | `https://charts.external-secrets.io` | `external-secrets.enabled` | yes | `external-secrets-2.15.0.tgz` | TBD |
| cert-manager | `v1.21.3` | `https://charts.jetstack.io` | `cert-manager.enabled` | yes | `cert-manager-v1.21.3.tgz` | TBD |

## Evidence

```text
$ helm dependency list charts/ztacore
NAME             VERSION  REPOSITORY                                             STATUS
spire            0.13.0   https://spiffe.github.io/helm-charts/                  ok
cilium           1.20.5   https://helm.cilium.io/                                ok
gatekeeper       3.23.1   https://open-policy-agent.github.io/gatekeeper/charts  ok
external-secrets 2.15.0   https://charts.external-secrets.io                     ok
cert-manager     v1.21.3  https://charts.jetstack.io                             ok
```

## Follow-up

- [ ] Verify each pinned version is available/approved in Iron Bank catalog for target IL4/IL5 submission.
- [ ] If an IB-approved version differs, plan upgrade with compatibility testing and update `Chart.yaml`, `Chart.lock`, and vendored archives.
- [ ] Re-run `helm dependency update`/`helm dependency build` only through reviewed change control; keep lock digest changes auditable.
- [ ] Add CI check to fail on unpinned chart dependency versions or lock drift.