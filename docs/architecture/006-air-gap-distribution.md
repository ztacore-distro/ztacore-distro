# ADR 006: Air-Gap Distribution Model

## Status
Accepted

## Context
ZTA core Distro targets DoD IL4/IL5 environments, many of which are air-gapped (no internet connectivity). Distribution must support:


-   Offline installation on classified networks


-   Signed artifacts for supply chain integrity


-   SBOMs for all components


-   Version-pinned dependencies

Options considered:


-   **OCI Registry mirror**: Mirror images to local registry (requires initial sync)


-   **Tarball distribution**: Single tarball with all images and charts (simple but large)


-   **ORAS bundles**: OCI Registry as Storage for air-gap bundles (modern, standard)


-   **Physical media**: USB drives, DVDs (secure but slow)

## Decision
Use **ORAS bundles** for air-gap distribution, with tarball fallback for legacy environments.

## Rationale

| Criterion | ORAS Bundles | Tarball | OCI Mirror | Physical Media | Winner |

| ----------- | ------------- | --------- | ------------ | ---------------- | -------- |

| **Standard** | OCI-standard | Custom | OCI-standard | N/A | ORAS |

| **Signed Artifacts** | Yes (cosign) | Yes | Yes | Yes | Tie |

| **SBOM Included** | Yes | Yes | Yes | Yes | Tie |

| **Version Pinning** | Yes | Yes | Yes | Yes | Tie |

| **Tooling** | oras CLI | tar | crane/skopeo | cp | ORAS |

| **Air-Gap Friendly** | Yes | Yes | Requires sync | Yes | Tie |

| **Size Efficiency** | Layer deduplication | Single blob | Layer deduplication | N/A | ORAS |

## Implementation


-   `oras` CLI for bundle creation and transfer


-   Cosign signatures on all artifacts


-   Syft SBOMs in SPDX and CycloneDX formats


-   Helm chart packaged with all dependencies vendored


-   Air-gap bundle includes: images, charts, values, policies, compliance artifacts

## Air-Gap Bundle Structure

```text

ZTA core-airgap-v0.1.0.tar
├── images/
│   ├── classification-labeler.tar
│   ├── SPIRE-trust-bundle-sync.tar
│   ├── policy-evidence-collector.tar
│   └── ztactl.tar
├── charts/
│   └── ZTA core-0.1.0.tgz
├── values-ironbank.YAML
├── sboms/
│   ├── *.SBOM.spdx.JSON
│   └── *.SBOM.cyclonedx.JSON
├── signatures/
│   ├── *.sig
│   └── *.pem
├── compliance/
│   ├── STIG/
│   └── OSCAL/
└── manifest.YAML

```text

## Consequences

### Positive


-   OCI-standard, interoperable with existing tools


-   Cosign signatures for supply chain integrity


-   SBOMs included for vulnerability management


-   Version-pinned dependencies


-   Layer deduplication reduces transfer size

### Negative


-   `oras` CLI must be installed on air-gap systems


-   Initial bundle creation requires internet-connected build system


-   Bundle sizes can be large for full stack

## Related ADRs


-   ADR 001: Cilium (Cilium images in air-gap bundle)


-   ADR 005: OSCAL evidence (compliance artifacts in bundle)

## References


-   ORAS: <https://oras.land/>


-   Cosign: <https://docs.sigstore.dev/>


-   Syft: <https://GitHub.com/anchore/syft>


-   DoD Iron Bank: <https://ironbank.dso.mil/>
