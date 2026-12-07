# FIPS Documentation Claim Audit

## Purpose

FP-30 asks for documentation that reflects FIPS status. This checker audits user-facing documentation (the root README and `docs/` outside `docs/superpowers/`) for overclaims and stale crypto guidance without asserting a FIPS GA status. It complements the [FIPS build guide](fips-build.md) and the [FIPS deployment guide](../operations/fips-deployment-guide.md).

## Validate

```bash
python3 scripts/fips-doc-claim-check.py --output dist/fips-doc-claim-check.json
```

| Check | Meaning |
|-------|---------|
| `docs.coverage.present` | `pass` when user-facing Markdown was found; `not_observed` when no documentation exists |
| `docs.claims.overclaim` | `fail` when a forbidden test-result or certification phrase appears; `pass` otherwise |
| `docs.crypto.deprecated-guidance` | `fail` on prescriptive deprecated crypto patterns; `pass` otherwise |
| `docs.disclaimer.fips-runbooks` | `pass` when every FIPS runbook carries the verbatim disclaimer; `fail` when one does not |
| `docs.status.vocabulary` | `fail` on an out-of-vocabulary status value in documentation; `pass` when all observed values are valid; `not_observed` when none appear |

| Status | Meaning |
|--------|---------|
| `pass` | The named structural condition was observed as expected |
| `fail` | The document was read and the condition did not hold |
| `unknown` | The condition could not be verified |
| `not_observed` | No document or value was available to inspect |
| `not_applicable` | The check does not apply to this surface |

Files that explicitly prohibit deprecated patterns are allowlisted, so a warning such as "do not use the deprecated boringcrypto path" is not treated as stale guidance. The audit is read-only: it writes only its JSON report and does not modify documentation.

## Limitations

- No FIPS GA, certification, CAVP, lab, full-system, or cluster-readiness claim is made.
- FP-30 remains Not Started pending FP-28; this slice audits claims only.
- The checker inspects plain text and fenced JSON status values; it does not validate external evidence or live systems.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
