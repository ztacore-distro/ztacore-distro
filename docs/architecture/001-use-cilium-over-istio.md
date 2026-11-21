# ADR 001: Use Cilium over Istio for Network Security

## Status
Accepted

## Context
ZTA core Distro requires a CNI that provides microsegmentation, encryption, and observability for DoD IL4/IL5 environments. The two primary options were:


-   **Istio**: Service mesh with sidecar proxy model, L7 traffic management, strong identity


-   **Cilium**: eBPF-based CNI with L3/L4/L7 network policy, WireGuard encryption, Hubble observability

## Decision
Use **Cilium** as the primary network security and connectivity solution, with Istio as an optional L7 service mesh layer.

## Rationale

| Criterion | Cilium | Istio | Winner |

| ----------- | -------- | ------- | -------- |

| **Performance** | eBPF-based, no sidecar overhead | Sidecar proxy adds latency | Cilium |

| **DoD Alignment** | Platform One standard, CNCF | CNCF but heavier | Cilium |

| **Encryption** | WireGuard native, node-level | mTLS via sidecars | Cilium |

| **Observability** | Hubble (eBPF-based flow logs) | Envoy access logs | Cilium |

| **Complexity** | Single CNI plugin | Control plane + sidecars | Cilium |

| **L7 Policy** | Limited (HTTP via FQDN) | Rich L7 policy | Istio |

| **Iron Bank** | Available | Available | Tie |

## Consequences

### Positive


-   Lower overhead, better performance for high-throughput workloads


-   Native WireGuard encryption without sidecar complexity


-   Hubble provides deep network observability


-   Single component to manage (CNI + network policy)


-   Aligned with Platform One / Big Bang

### Negative


-   L7 policy capabilities more limited than Istio


-   May need Istio for complex L7 traffic management (can layer on top)


-   eBPF requires kernel version >= 5.7 and specific privileges

## Implementation


-   Cilium deployed via Helm chart (version-pinned at 1.20.5)


-   WireGuard encryption enabled by default


-   Hubble metrics and flow logs enabled


-   CiliumNetworkPolicy for microsegmentation


-   Default-deny posture with explicit allow policies

## Related ADRs


-   ADR 006: Air-gap distribution (Cilium images must be available in air-gap bundles)

## References


-   Cilium Documentation: <https://docs.Cilium.io/>


-   DoD ZTA RA v2.0, Network/Environment Pillar


-   Platform One Big Bang: <https://repo1.dso.mil/platform-one/big-bang/bigbang>
