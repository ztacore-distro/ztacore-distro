# Security Policy

## Supported Versions

| Version | Supported          |

| ------- | ------------------ |

| 0.1.x   | :white_check_mark: |

| < 0.1   | :x:                |

Only the latest minor release receives security updates. Upgrade promptly.

## Reporting a Vulnerability

**Do not report security vulnerabilities via public GitHub issues.**

### Preferred: Coordinated Disclosure

Email: **security@ZTA core.io**

Include:

-   Description of the vulnerability

-   Steps to reproduce

-   Affected versions/components

-   Potential impact (CVSS score if known)

-   Suggested fix (if any)

-   Your contact information

### Alternative: GitHub Security Advisories

Use [GitHub Security Advisories](<https://GitHub.com/ZTA> core-distro/security/advisories/new) for private reporting.

## Response Timeline

| Severity (CVSS) | Acknowledgment | Initial Assessment | Fix Target | Disclosure |

| ----------------- | ---------------- | ------------------- | ------------ | ------------ |

| Critical (≥ 9.0) | 24 hours       | 72 hours          | 7 days     | 30 days    |

| High (7.0–8.9)   | 48 hours       | 5 days            | 14 days    | 45 days    |

| Medium (4.0–6.9) | 5 days         | 10 days           | 30 days    | 90 days    |

| Low (< 4.0)      | 10 days        | 30 days           | Next release | Next release |

## Vulnerability Handling Process

1.  **Acknowledgment**: Security team confirms receipt within SLA

2.  **Triage**: Assess validity, impact, affected components

3.  **Fix Development**: Private fork/branch, minimal fix, tests added

4.  **Testing**: CI + manual verification, regression tests

5.  **Release**: Patch release with security label, signed artifacts

6.  **Disclosure**: Public advisory after fix available (coordinated with reporter)

7.  **CVE Request**: Project requests CVE for tracked vulnerabilities

## Scope

### In Scope

-   ZTA core Distro operators (classification-labeler, SPIRE-trust-bundle-sync, policy-evidence-collector)

-   CLI (ztactl)

-   Helm charts and Kustomize overlays

-   Rego policies (Gatekeeper constraints)

-   Cedar policies (runtime ABAC)

-   CI/CD pipeline (supply chain)

-   Demo environment (kind-based)

### Out of Scope

-   Upstream dependencies (SPIRE, Cilium, OPA, Cedar, Kubernetes) — report to their security processes

-   Infrastructure (GitHub, GHCR, Iron Bank) — report to platform vendors

-   User-deployed configurations (custom policies, values) — user responsibility

-   Social engineering, physical security, operational security

## Supply Chain Security

### Build Integrity

-   All releases built via GitHub Actions (reproducible)

-   SLSA Level 3 provenance via goreleaser + Sigstore

-   Cosign signatures on all artifacts (images, Helm charts, binaries, SBOMs)

-   SBOMs in SPDX and CycloneDX formats (Syft)

### Dependency Management

-   `dependabot.yml` for automated dependency updates

-   All Go dependencies checksummed in `Go.sum`

-   Helm chart dependencies pinned to digests

-   Base images pinned to SHA digests (ubi-minimal/distroless)

-   No unpinned `latest` tags in any configuration

### Image Signing

```Bash

# Verify image signature
cosign verify --certificate-OIDC-issuer <https://token.actions.githubusercontent.com> \
  --certificate-identity-regexp "<https://GitHub.com/ZTA> core-distro/.GitHub/workflows/.*" \
  ghcr.io/ZTA core-distro/operator-name:tag

```text

## DoD / Federal Compliance

### STIG Compliance

-   All container images scan clean against STIG Container v1r8+

-   All kubernetes manifests scan clean against STIG kubernetes v1r12+

-   Deviations documented in POA&M with compensating controls

### FIPS 140-3

-   Go toolchain: FIPS-validated module (Go 1.22+ `crypto/fips140`)

-   SPIRE: EC-P384 CA keys (FIPS-approved)

-   TLS 1.3 only, approved cipher suites

-   No MD5, SHA-1, RC4, DES, 3DES in any configuration

### RMF / ATO Support

-   OSCAL component definitions generated per release

-   Control mappings to NIST 800-53 Rev 5 maintained

-   Continuous monitoring evidence via policy-evidence-collector

-   POA&M template included in compliance artifacts

## Security Best Practices for Users

### Deployment

-   Always use Iron Bank images in production

-   Enable PodSecurity admission (restricted profile)

-   Enforce NetworkPolicies (Cilium default-deny)

-   Use External Secrets Operator + Vault (no secrets in Git)

-   Enable audit logging on all clusters

### Configuration

-   Set `global.ironBank: true` in values

-   Pin all image tags to digests

-   Enable `global.stigProfile` for your environment

-   Review and customize `classification` labels per namespace

-   Rotate SPIRE CA annually (automated via operator)

### Monitoring

-   Deploy Hubble (Cilium observability) for network flows

-   Alert on Gatekeeper constraint violations

-   Monitor SPIRE registration entry anomalies

-   Collect Cedar audit logs for authorization decisions

-   Forward logs to SIEM (Splunk, Elastic, etc.)

## Security Contacts

| Role | Contact |

| ------ | --------- |

| Security Team | security@ZTA core.io |

| TSC Chair | tsc-chair@ZTA core.io |

| Maintainer On-Call | #ZTA core-security Slack |

## Acknowledgments

We thank all security researchers who responsibly disclose vulnerabilities. Contributors credited in security
advisories (unless anonymity requested).

---

**Last Updated**: 2024-11-20
**Version**: 1.0
