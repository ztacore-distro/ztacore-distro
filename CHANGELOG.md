# Changelog

All notable changes to the ZTA Core Distro are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-11-21

### Added

- Initial ZTA Core Distro distribution for DoD Impact Levels 4/5, combining
  SPIFFE/SPIRE workload identity, OPA Gatekeeper admission control, Cedar runtime
  authorization, and Cilium microsegmentation.
- Umbrella Helm chart (`charts/ztacore`) with version-pinned dependencies:
  SPIRE 0.13.0, Cilium 1.20.5, Gatekeeper 3.23.1, External Secrets 2.15.0,
  Cert-Manager v1.21.3.
- Custom operators: ClassificationLabeler, SPIRETrustBundleSync, PolicyEvidenceCollector.
- Rego (Gatekeeper) and Cedar policies for DoD STIG compliance.
- SPIRE server/agent configs and cross-cluster trust domain federation.
- Cilium network policies and encryption configuration.
- kind-based demo environment with verification steps.
- `ztactl` CLI for demo, deploy, and evidence collection.
- STIG, OSCAL, and NIST 800-53 control mapping automation.

### Fixed

- Helm subchart value keys renamed to DNS-valid lowercase forms
  (`external-secrets`, `cert-manager`) to produce valid Kubernetes resource names.

## [Unreleased]

### Planned

- Multi-cluster SPIRE federation automation.
- Cedar policy language server.
- Air-gap bundle tooling.
- FIPS 140-3 validated module integration.

[0.1.0]: https://github.com/ztacore-distro/ztacore-distro/releases/tag/v0.1.0
