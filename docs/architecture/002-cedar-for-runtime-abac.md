# ADR 002: Use Cedar for Runtime ABAC Authorization

## Status
Accepted

## Context
ZTA Core Distro requires runtime authorization for workload-to-resource access decisions. Options considered:
- **OPA/Rego**: General-purpose policy engine, widely adopted in Kubernetes (Gatekeeper)
- **Cedar**: Purpose-built ABAC language from AWS, formal verification, human-readable
- **Custom Go code**: Maximum control, maximum maintenance burden

## Decision
Use **Cedar** for runtime ABAC authorization, complementing OPA/Rego for admission-time policy enforcement.

## Rationale

| Criterion | Cedar | OPA/Rego | Custom Go | Winner |
|-----------|-------|----------|-----------|--------|
| **Purpose** | ABAC-specific | General-purpose | N/A | Cedar |
| **Readability** | Human-readable, schema-based | Complex, logic-programming | Developer-readable | Cedar |
| **Formal Verification** | Built-in | None | Manual | Cedar |
| **Kubernetes Integration** | Sidecar/library | Native (Gatekeeper) | Custom | OPA |
| **Performance** | Fast evaluation | Fast | Fast | Tie |
| **DoD Adoption** | Growing (CEDAR pilot programs) | Established | N/A | OPA |
| **Schema Enforcement** | Built-in | None | Manual | Cedar |

## Decision: Cedar for Runtime, Rego for Admission
- **Cedar**: Runtime ABAC (workload-to-resource, classification enforcement, trust domain isolation)
- **OPA/Rego**: Admission-time (K8s resource validation, STIG compliance, pod security)

## Consequences

### Positive
- Cedar policies are human-readable and auditable
- Formal verification prevents policy logic errors
- Schema-based entity types prevent invalid policies
- Clear separation: Rego for K8s structure, Cedar for business logic

### Negative
- Two policy languages to learn and maintain
- Cedar sidecar adds deployment complexity
- Smaller community than OPA
- Cedar SDK integration required in workloads

## Implementation
- Cedar schema in `policies/cedar/schema.json` with Workload, Resource, Action entity types
- Cedar policies in `policies/cedar/policies/` with classification and trust domain controls
- Cedar sidecar pattern for workload authorization
- Cedar audit logging for authorization decisions

## Related ADRs
- ADR 001: Cilium (network layer complements Cedar authorization)
- ADR 005: OSCAL evidence generation (Cedar policies feed evidence)

## References
- Cedar Language: https://cedarpolicy.com/
- AWS Cedar: https://github.com/cedarpolicy/cedar
- DoD ZTA RA v2.0, Application/Workload Pillar