# FIPS Policy-Eval Readiness

## Purpose

FP-25 calls for Cedar and Gatekeeper policy evaluation in FIPS mode. This runbook records only locally observable policy-test evidence: the Cedar evaluator tests and the Rego unit tests. It does not observe admission control or a FIPS cluster. For the ordered operator path, see the [FIPS deployment guide](../operations/fips-deployment-guide.md).

## Validate

```bash
make fips-policy-eval-check
```

This writes `dist/fips-policy-eval.json`. The report contains:

| Check | Meaning |
|-------|---------|
| `policy.eval.inputs` | Cedar and Rego policy files exist and are non-empty |
| `policy.eval.cedar-local` | Local Cargo/Cedar evaluator tests ran with at least one pass and no failures |
| `policy.eval.rego-local` | Local OPA/Rego unit tests ran with at least one pass and no failures |
| `policy.eval.gatekeeper-admission` | Always `not_observed`: no live Gatekeeper admission decision was inspected |
| `policy.eval.fips-cluster` | Always `not_observed`: no FIPS cluster or `fips=1` host observation was available |
| `policy.eval.cedar-crypto-capability` | Always `unknown`: no vetted vendor attestation for aws-lc-rs was supplied |

| Status | Meaning |
|--------|---------|
| `pass` | The named local suite ran, reported at least one passing test, and reported no failures |
| `fail` | The suite exited nonzero or reported a failing test |
| `unknown` | The tool ran but its output could not be parsed into a test summary |
| `not_observed` | The tool was unavailable, was skipped, or reported zero tests |
| `not_applicable` | The check does not apply to this surface |

`unknown` and `not_observed` are never upgraded to `pass`. A `pass` on a local suite describes that suite only; it does not mean Gatekeeper enforced a policy, that mTLS used FIPS ciphers, or that the system operates in FIPS mode.

## Limitations

- FP-25 remains Not Started: local Cedar and Rego test evidence is available, but full acceptance requires observed Gatekeeper evaluation in a real FIPS cluster.
- No mTLS, CAVP, lab, certificate, or full-system FIPS claim is made.
- Cedar's aws-lc-rs FIPS capability stays `unknown` without vetted vendor attestation; no upstream component is marked FIPS-compliant by this runbook.
- No package is assembled, published, or submitted to a customer or lab.

For the current cross-cutting status, see [FIPS progress summary](fips-progress.md).

This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.
