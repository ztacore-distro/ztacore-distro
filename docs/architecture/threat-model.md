# Threat Model - ZTA core Distro

## Methodology: STRIDE

## Assets

| Asset | Description | Classification |

| ------- | ------------- | ---------------- |

| SPIRE CA keys | Root CA keys for X.509-SVID issuance | TS/SCI |

| SPIRE trust bundles | Federated trust domain bundles | SECRET |

| Policy definitions | Rego and Cedar policies | CUI |

| Classification labels | Resource classification metadata | CUI/SECRET/TS |

| OSCAL evidence | Compliance evidence artifacts | CUI |

| Workload identities | SPIFFE IDs for workloads | CUI/SECRET |

| mTLS certificates | X.509-SVID certificates | SECRET |

## Threats and Mitigations

### Spoofing (S)

| Threat | Asset | Impact | Mitigation |

| -------- | ------- | -------- | ------------ |

| Workload identity spoofing | Workload identities | High | SPIFFE/SPIRE with X.509-SVID, mTLS |

| SPIRE server impersonation | SPIRE CA keys | Critical | EC_P384 keys, mutual TLS, network segmentation |

| Policy definition tampering | Policy definitions | High | GitOps, signed commits, cosign |

| Trust bundle spoofing | SPIRE trust bundles | High | Bundle endpoint over HTTPS, certificate validation |

### Tampering (T)

| Threat | Asset | Impact | Mitigation |

| -------- | ------- | -------- | ------------ |

| Policy modification | Policy definitions | High | Gatekeeper constraints, OPA admission control |

| Classification label modification | Classification labels | High | Validating webhook, Gatekeeper constraints |

| SPIRE configuration tampering | SPIRE config | Critical | RBAC, sealed secrets, image signing |

| Container image tampering | Container images | Critical | Cosign signatures, SBOMs, Iron Bank |

### Repudiation (R)

| Threat | Asset | Impact | Mitigation |

| -------- | ------- | -------- | ------------ |

| Policy denial | Policy decisions | Medium | Cedar audit logs, Gatekeeper audit events |

| Access denial | Workload access | Medium | SPIRE audit logs, centralized logging |

| Evidence denial | OSCAL evidence | Medium | Immutable storage, signed artifacts |

### Information Disclosure (I)

| Threat | Asset | Impact | Mitigation |

| -------- | ------- | -------- | ------------ |

| Cross-classification data flow | Classification labels | Critical | Cedar ABAC, Cilium NetworkPolicies, default-deny |

| SPIFFE ID leakage | Workload identities | Medium | mTLS, SPIFFE SDS, limited SVID scope |

| Trust bundle exposure | SPIRE trust bundles | Medium | HTTPS endpoints, network segmentation |

| Evidence exposure | OSCAL evidence | Medium | RBAC, encrypted storage, access logging |

### Denial of Service (D)

| Threat | Asset | Impact | Mitigation |

| -------- | ------- | -------- | ------------ |

| SPIRE server unavailability | SPIRE CA | High | HA deployment (2-3 replicas), PostgreSQL HA |

| Gatekeeper policy storm | Gatekeeper | Medium | Audit interval tuning, constraint limits |

| Cilium dataplane overload | Cilium | Medium | eBPF optimization, resource limits |

| Trust bundle sync failure | TrustBundleSync | Medium | Retry with backoff, status conditions |

### Elevation of Privilege (E)

| Threat | Asset | Impact | Mitigation |

| -------- | ------- | -------- | ------------ |

| Privileged container execution | Container runtime | Critical | Gatekeeper no-privileged constraint, PodSecurityStandard restricted |

| Cross-classification access | Classification labels | Critical | Cedar forbid rules, Cilium deny-cross-classification |

| Service account token theft | k8s service accounts | High | Token mounting disabled, SPIFFE CSI driver |

| SPIRE registration entry abuse | SPIRE entries | High | RBAC on SPIRE server, attenuated tokens |

## Risk Assessment

| Risk | Likelihood | Impact | Risk Level | Owner |

| ------ | ----------- | -------- | ------------ | ------- |

| Cross-classification data leakage | Low | Critical | High | Security Team |

| SPIRE CA key compromise | Low | Critical | High | Platform Team |

| Policy bypass via misconfiguration | Medium | High | High | DevSecOps Team |

| Container escape via privileged container | Low | Critical | High | Platform Team |

| Trust bundle sync failure | Medium | Medium | Medium | Platform Team |

## Residual Risk

After applying mitigations, all Critical risks are reduced to Medium or Low. Remaining risks are tracked in the POA&M.

## Review Cycle

Threat model reviewed:


-   Quarterly


-   On major architecture changes (ADR)


-   On new threat intelligence


-   Before each release
