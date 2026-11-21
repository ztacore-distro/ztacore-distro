# ADR 003: SPIRE Trust Domain Federation for Cross-Cluster Trust

## Status
Accepted

## Context
ZTA core Distro supports multi-cluster deployments across classification boundaries (NIPR/SIPR). Each cluster runs its own SPIRE server with a unique trust domain. Workloads in one cluster need to communicate with workloads in another cluster using mTLS.

Options for cross-cluster trust:


-   **Manual trust bundle exchange**: Operators manually copy bundles between clusters


-   **SPIRE Federation**: SPIRE native federation with bundle endpoints


-   **Trust Bundle Sync Operator**: Custom operator that automates bundle synchronization


-   **Centralized SPIRE**: Single SPIRE server for all clusters (single point of failure)

## Decision
Use **SPIRE Trust Domain Federation** with a custom **Trust Bundle Sync Operator** for automated cross-cluster trust bundle synchronization.

## Rationale

| Criterion | Federation | Bundle Sync | Centralized | Winner |

| ----------- | ------------ | ------------- | ------------- | -------- |

| **Automation** | Manual/semi | Fully automated | Automated | Bundle Sync |

| **HA** | Per-cluster HA | Per-cluster HA | Single point of failure | Federation/Sync |

| **Classification Boundaries** | Respects boundaries | Respects boundaries | Crosses boundaries | Federation/Sync |

| **Operational Complexity** | Medium | Low (operator) | Low | Bundle Sync |

| **DoD Alignment** | Classification-aware | Classification-aware | Not aligned | Federation/Sync |

## Implementation


-   Each cluster runs independent SPIRE server with its own trust domain


-   TrustBundleSync CRD defines source/target clusters and trust domain


-   Operator fetches bundle from source SPIRE `/bundle` endpoint


-   Operator writes bundle to target SPIRE server


-   Retry with exponential backoff on failures


-   Status conditions track sync health

## Cross-Classification Considerations


-   SIPR ↔ NIPR federation requires CDS (Cross-Domain Solution) approval


-   Federation relationships must be documented in ATO package


-   Trust domains must be unique per classification level

## Consequences

### Positive


-   Automated trust bundle rotation and synchronization


-   Per-cluster HA eliminates single point of failure


-   Classification boundaries respected


-   Operator handles failure recovery

### Negative


-   Additional operator to maintain


-   Federation requires network connectivity between clusters


-   CDS approval needed for cross-classification federation

## References


-   SPIFFE/SPIRE Documentation: <https://SPIFFE.io/docs/>


-   SPIRE Helm Chart: <https://GitHub.com/SPIFFE/Helm-charts>


-   DoD ZTA RA v2.0, ICAM Pillar
