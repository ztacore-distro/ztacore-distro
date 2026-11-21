# Governance

This document describes the governance model for the ZTA core Distro project.

## Project Mission

ZTA core Distro provides a production-hardened, Iron Bank-ready distribution of SPIFFE/SPIRE + OPA/Cedar + Cilium for
DoD Impact Levels 4/5, enabling Zero Trust Architecture compliance with DoD ZTA RA v2.0 (2027 deadline).

## Governance Principles

-   **Open**: All decisions and discussions happen in public (GitHub issues, discussions, meetings)

-   **Vendor-neutral**: No single organization controls the project direction

-   **Meritocratic**: Influence earned through consistent, quality contributions

-   **Inclusive**: Welcoming to all contributors regardless of affiliation

-   **Transparent**: Decision-making processes documented and accessible

## Roles

### Maintainers

Maintainers have write access to the repository and are responsible for:

-   Reviewing and merging pull requests

-   Triaging issues

-   Cutting releases

-   Setting technical direction within project scope

**Becoming a Maintainer:**

-   Consistent contributions (code, reviews, docs, testing) over 3+ months

-   Demonstrated understanding of project architecture and DoD compliance requirements

-   Nominated by existing maintainer, approved by 2/3 majority of current maintainers

-   Maximum 1 maintainer per organization to ensure vendor neutrality

**Maintainer Emeritus:** Maintainers inactive for 12+ months move to emeritus status (read-only access, can be
reinstated on request).

### Technical Steering Committee (TSC)

The TSC provides strategic oversight:

-   5-7 members elected from maintainers (staggered 2-year terms)

-   Approves major architectural changes (ADRs)

-   Resolves technical disputes

-   Manages project roadmap and release cadence

-   Represents project to CNCF (if/when accepted)

### Contributors

Anyone who submits PRs, reviews code, writes docs, reports issues, or helps users. All contributions valued equally
regardless of type.

## Decision Making

### Lazy Consensus (Default)

Most decisions use lazy consensus:

-   Proposal posted as GitHub issue/PR with "governance" label

-   5 business days for objections

-   No objections → approved

-   Objections → discussion → consensus or TSC vote

### TSC Vote

Required for:

-   Adding/removing maintainers

-   Major architectural changes (new operators, policy engine changes)

-   CNCF graduation/sandbox applications

-   Breaking changes to public APIs (CRDs, CLI, policy schemas)

-   Budget/spending decisions (if project gains funding)

Voting: Simple majority of TSC members present (quorum = 50%+1). TSC chair breaks ties.

### Emergency Decisions

Security vulnerabilities (CVSS ≥ 7.0) or critical regressions:

-   Any maintainer can push hotfix with "security" or "hotfix" label

-   Post-hoc notification to TSC within 24 hours

-   Full review at next TSC meeting

## Meetings

-   **TSC Monthly**: First Tuesday, 30 min, public (recorded)

-   **Maintainers Bi-weekly**: Alternate Tuesdays, 30 min, maintainers only

-   **Community Quarterly**: Public demo + Q&A, announced 2 weeks prior

-   **Ad-hoc**: As needed, announced in #ZTA core-governance Slack

Agendas posted 48 hours before. Minutes in `docs/governance/meeting-notes/`.

## Code of Conduct

Enforced per [CNCF Code of Conduct](<https://GitHub.com/CNCF/foundation/blob/main/code-of-conduct.md).> Reports to
conduct@ZTA core.io (TSC chair + 1 maintainer). Violations may result in temporary or permanent bans.

## Conflict of Interest

Maintainers/TSC members must disclose:

-   Employer relationships with competing projects

-   Financial interests in related vendors

-   Recusal from votes where conflict exists

## Licensing

All contributions licensed under Apache 2.0 (see LICENSE). New dependencies must be Apache 2.0, MIT, BSD-3, or
compatible. GPL/AGPL dependencies prohibited for DoD compliance.

## Release Cadence and Versioning

-   Releases follow Semantic Versioning (MAJOR.MINOR.PATCH).

-   Minor releases (X.0) ship new policy capabilities and operators.

-   Patch releases (X.Y.Z) ship fixes and documentation.

-   Release cadence: every 6 weeks, plus critical security fixes outside the cadence.

## Security

See [SECURITY.md](SECURITY.md) for vulnerability disclosure process.

## Trademarks

"ZTA core Distro" and logo are project trademarks. Usage per CNCF trademark guidelines (if accepted). Non-project forks
must not use project name without permission.

## Amendments

Governance changes require:

-   TSC proposal + 14-day community comment period

-   2/3 TSC vote

-   CNCF notification (if sandbox/incubating/graduated)

---

**Maintainers** (initial): [To be populated at v0.1.0 release]

**TSC Chair**: [To be elected at first TSC meeting]

**Project Email**: governance@ZTA core.io
