# Contributing to ZTA Core Distro

Thank you for contributing! This project supports DoD Zero Trust Architecture — your work helps secure federal systems.

## Quick Start

```bash
# 1. Fork and clone
git clone https://github.com/your-org/ztacore-distro.git
cd ztacore-distro

# 2. Install tools
make install-tools

# 3. Run demo to verify setup
make demo

# 4. Run tests
make test
```

## Ways to Contribute

| Area | Skills Needed | Good First Issues |
|------|---------------|-------------------|
| **Operators** (Go) | Kubernetes controllers, CRDs, SPIRE, Cedar | Labeler webhook tests, bundle sync retries |
| **Policies** (Rego/Cedar) | OPA, Cedar, ABAC, DoD STIGs | Constraint templates, Cedar policies |
| **Helm/Kustomize** | Kubernetes packaging, GitOps | Overlay improvements, chart testing |
| **Compliance** | OSCAL, STIG, RMF, NIST 800-53 | Evidence collector, scan automation |
| **Documentation** | Technical writing, Mermaid, ADRs | Runbooks, architecture diagrams |
| **CI/CD** | GitHub Actions, goreleaser, cosign | Pipeline optimization, SBOM signing |

## Development Workflow

### 1. Find or Create an Issue

- Check [GitHub Issues](https://github.com/ztacore-distro/issues) for "good first issue", "help wanted"
- For new features: open a **Design Discussion** issue first (architectural changes need ADR)
- For bugs: include reproduction steps, expected vs actual behavior, logs

### 2. Create a Branch

```bash
git checkout -b feat/short-description
# or
git checkout -b fix/short-description
```

Branch naming: `feat/`, `fix/`, `docs/`, `refactor/`, `test/`, `chore/`

### 3. Develop with TDD

**This project requires Test-Driven Development:**
1. Write failing test first
2. Watch it fail
3. Write minimal code to pass
4. Run full test suite
5. Refactor if needed

```bash
# Run tests for your component
make test-unit           # All unit tests
make test-conformance    # Policy tests
cd operators/your-operator && go test -v ./...
```

### 4. Code Standards

#### Go (Operators, CLI)
- Go 1.22+, `gofmt`/`goimports` formatted
- `golangci-lint` clean (`make lint-go`)
- Interfaces over concrete types
- Errors wrapped with `fmt.Errorf("...: %w", err)`
- Context passed through all call chains
- Structured logging with `zap` or `logr`

#### Rego (Gatekeeper Policies)
- OPA 0.60+ syntax
- Unit tests in `policies/rego/test/`
- `opa fmt` formatted
- Constraint templates in `templates/`, constraints in `constraints/<env>/`

#### Cedar (Runtime ABAC)
- Cedar 0.18+ syntax
- Schema in `policies/cedar/schema.json`
- Policies in `policies/cedar/policies/*.cedar`
- Tests in `policies/cedar/test/*.cedar`

#### Helm/Kustomize
- Helm 3.14+, Kustomize 5.4+
- `helm lint` and `kube-score` clean
- Values documented in `values.schema.json`
- Overlays in `gitops/overlays/<env>/`

#### Documentation
- Markdown with `markdownlint` clean
- ADRs in `docs/architecture/` (see template)
- Mermaid diagrams for architecture/flows
- Runbooks in `docs/operations/`

### 5. Commit Messages

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <subject>

<body>

<footer>
```

Types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `perf`, `security`

Scopes: `operator`, `policy`, `chart`, `cli`, `demo`, `compliance`, `docs`, `ci`

Examples:
```
feat(operator): add classification validation webhook

Adds validating webhook to reject pods with classification
higher than namespace. Closes #123.

fix(policy): correct Cedar schema for cross-trust-domain

Action entity missing trustDomain attribute. Fixes authz
denial for federated workloads.
```

### 6. Pull Requests

- **Title**: Conventional commit format
- **Description**: What, why, how tested
- **Labels**: Add appropriate labels (`feat`, `fix`, `docs`, etc.)
- **Tests**: All CI checks must pass
- **Review**: At least 1 maintainer approval required
- **Size**: Keep PRs focused (<500 lines changed preferred)

PR template auto-populates — fill all sections.

### 7. Release Process

Maintainers only:
1. Update `VERSION` file
2. Push tag: `git tag -s vX.Y.Z -m "Release vX.Y.Z"`
3. GitHub Actions builds, signs, publishes
4. Verify release artifacts
5. Announce in #ztacore-releases Slack

## DoD-Specific Guidelines

### Classification Awareness
- Never commit actual classified data
- Use placeholder classifications: `CUI`, `SECRET`, `TS` in examples
- Test with classification labels in demo environment

### Compliance
- All changes must pass STIG scans (`make scan`)
- New policies must map to NIST 800-53 Rev 5 controls
- OSCAL evidence generation must not regress

### Iron Bank Compatibility
- Base images: UBI-minimal or Distroless only
- No privileged containers in charts
- All images signed with cosign
- SBOM generated for every release

## Getting Help

- **Slack**: #ztacore on CNCF Slack (or project Slack if standalone)
- **Discussions**: GitHub Discussions for questions/ideas
- **Office Hours**: Bi-weekly maintainer office hours (see calendar)
- **Mentorship**: Ask for a mentor in your first issue

## Recognition

All contributors listed in `AUTHORS.md` (auto-generated from commits). Significant contributors invited to maintainer track.

---

**Questions?** Open a GitHub Discussion or ask in Slack. We're here to help.