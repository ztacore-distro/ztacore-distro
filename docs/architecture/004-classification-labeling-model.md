# ADR 004: Classification Labeling Model for DoD Resources

## Status
Accepted

## Context
ZTA core Distro operates in classified environments (CUI, SECRET, TS). kubernetes resources must carry classification labels for:


-   Policy enforcement (Cedar ABAC, Cilium NetworkPolicies)


-   Access control decisions


-   Audit and accountability


-   Data handling procedures

Options considered:


-   **Namespace-only labels**: Classification at namespace level, inherited by pods


-   **Resource-level labels**: Each resource has its own classification label


-   **Dual labels**: Both namespace and resource-level labels with validation


-   **Annotations**: Use annotations instead of labels (not queryable by NetworkPolicies)

## Decision
Use **dual labels** - both namespace and resource-level `classification` labels, with a validating webhook to prevent conflicts (e.g., SECRET pod in CUI namespace).

## Rationale

| Criterion | Namespace-only | Resource-level | Dual Labels | Annotations | Winner |

| ----------- | ---------------- | ---------------- | ------------- | ------------- | -------- |

| **Cilium NetworkPolicy** | ✓ (namespaceSelector) | ✓ (podSelector) | ✓ (both) | ✗ (not usable) | Dual |

| **Cedar ABAC** | ✓ | ✓ | ✓ (both) | ✗ | Dual |

| **Gatekeeper** | ✓ | ✓ | ✓ (both) | ✓ | Dual |

| **Conflict Prevention** | ✗ | ✗ | ✓ (webhook) | ✗ | Dual |

| **Granularity** | Coarse | Fine | Both | Fine | Dual |

| **Operational Simplicity** | Simple | Complex | Medium | Simple | Dual |

## Implementation

### Label Schema


-   Key: `classification`


-   Values: `CUI`, `SECRET`, `TS`


-   Applied to: Namespaces, Pods, Deployments, Services, ConfigMaps, Secrets

### Classification Labeler Operator


-   Watches `ClassificationPolicy` CRDs


-   Computes effective classification from namespace selectors


-   Applies labels to matching resources


-   Validating webhook rejects conflicting labels

### Classification Hierarchy

```text

CUI < SECRET < TS

```text


-   Read up: Not allowed (SECRET workload cannot read CUI resource if marked higher)


-   Write down: Not allowed (SECRET workload cannot write to CUI resource)


-   Cedar policies enforce: `workload.classification <= resource.classification` for Read


-   Cedar policies enforce: `workload.classification == resource.classification` for Write

## Consequences

### Positive


-   Fine-grained classification control per resource


-   Cilium NetworkPolicies can use namespaceSelector for segmentation


-   Cedar policies can enforce classification-based authorization


-   Webhook prevents misconfiguration

### Negative


-   Additional operator to manage


-   Label conflicts require manual resolution


-   Classification changes require label updates on all resources

## Related ADRs


-   ADR 002: Cedar for runtime ABAC (uses classification labels)


-   ADR 001: Cilium (network policies use classification labels)

## References


-   DoD ZTA RA v2.0, Data Pillar


-   NIST SP 800-53 Rev 5, AC-3 (Access Enforcement)


-   CNSSI 4009, CNSSP 12
