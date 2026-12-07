# FIPS OSCAL Evidence

## Purpose

FP-27 asks for OSCAL evidence in FIPS mode. `ztactl evidence --fips-input` merges a `fips-evidence.json` artifact into the policy component-definition additively: existing policy components and properties stay in place, and FIPS components and properties are appended. See the [FIPS deployment guide](../operations/fips-deployment-guide.md) and [evidence package readiness](fips-evidence-package.md) for related paths.

## Generate

```bash
ztactl evidence --fips-input dist/fips-evidence.json -o dist/oscal-evidence.json
```

For the standalone FIPS fragment only:

```bash
make fips-evidence-oscal
```

The merged document declares OSCAL version `1.1.3`. Every status is copied verbatim; `unknown` and `not_observed` are never upgraded to `pass`. Inputs containing a status outside the allowed vocabulary are rejected rather than coerced.

Before OSCAL props are built, `ztactl evidence --fips-input`, `ztactl evidence fips generate`, and `scripts/fips-evidence-to-oscal.py` all reject check IDs that are empty, longer than 128 characters, or outside `[A-Za-z0-9][A-Za-z0-9._-]*` as not CRD-safe. Malformed IDs are rejected, not sanitized. This gate covers ID shape only; it does not establish CRD schema validation, live cluster ingestion, or live FIPS-stack evidence.

## Validate

```bash
python3 scripts/fips-oscal-check.py --input dist/oscal-evidence.json --output dist/fips-oscal-check.json
```

| Check | Meaning |
|-------|---------|
| `oscal.shape.document` | `pass` when a component-definition object is present; `fail` when the document is empty, malformed, or missing that object; `not_observed` when no document was supplied |
| `oscal.version.declared` | `pass` when the declared version is `1.1.3`; `fail` otherwise |
| `oscal.disclaimer.present` | `pass` when the verbatim disclaimer is in the metadata properties; `fail` otherwise |
| `oscal.status.vocabulary` | `pass` when all status properties use the allowed vocabulary; `fail` on an out-of-vocabulary value; `unknown` when none were observed |
| `oscal.claims.overclaim` | `fail` when forbidden test-result or certification phrases appear; `pass` otherwise |

| Status | Meaning |
|--------|---------|
| `pass` | The named structural condition was observed as expected |
| `fail` | The document was read and the condition did not hold |
| `unknown` | The condition could not be verified |
| `not_observed` | No document was available to inspect |
| `not_applicable` | The check does not apply to this surface |

This is a structural check only; it is not OSCAL schema validation and does not establish conformance to the OSCAL specification.

## Limitations

- FP-27 remains in progress: live FIPS-stack evidence and full CRD-safe ingestion are still pending. All three OSCAL generation paths reject IDs that are empty, longer than 128 characters, or outside `[A-Za-z0-9][A-Za-z0-9._-]*`; no CRD schema validation is claimed.
- No CAVP results, lab engagement, certificate, or full-system FIPS claim is made.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
