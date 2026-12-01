# FIPS STIG Scan Readiness Design

## Intent

FP-26 asks for a STIG scan in FIPS mode with no FIPS-related findings. There is no FIPS cluster, no `fips=1` host observation, no `kube-bench` binary, and no FIPS-mode scan artifact in this repository. This slice records only locally observable STIG inputs and scanner availability. It produces an evidence-shaped JSON report while leaving every scan-result boundary explicitly unobserved. It is readiness input evidence, not FP-26 acceptance.

## Goals

- Emit a JSON report whose checks use exactly `pass|fail|unknown|not_observed|not_applicable`.
- Report local STIG input artifacts as `pass` only when each required file exists and is non-empty; `fail` when a present file is empty; `not_observed` when any required file is missing.
- Report `checkov` and `trivy` tool availability as local observations; report `kube-bench` availability separately and never infer a cluster scan from tool presence.
- Keep FIPS-mode STIG scan and FIPS-related findings `not_observed`.
- Carry the verbatim disclaimer in the script and runbook.
- Leave FP-26 `Not Started` and add only a tracker note.

## Non-goals / anti-goals

- No claim that a STIG scan ran, passed, or produced SARIF/HTML findings.
- No claim about FIPS-related findings, cluster profile compliance, mTLS ciphers, or any production enforcement.
- No CAVP result, lab validation, certificate, or full-system FIPS claim.
- No upstream component marked FIPS-compliant without vetted attestation.
- No change to the standard non-FIPS path and no host mutation.

## Constraints

- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go >= 1.26.12. No `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- `checkov` and `trivy` are installed locally; `kube-bench` is not. The checker must not run a scan or duplicate `compliance/stig/scan.sh` inside `make test-fips-scripts`.
- Source files are not mutated; the script writes only its JSON output path.
- The new runbook must satisfy `scripts/fips-doc-claim-check.py`: verbatim disclaimer, no overclaim phrases, no deprecated guidance.

## Approaches

1. **Local input + tool availability checker (chosen).** One Python script inspects the existing STIG configuration/policy files and probes local scanner binaries, then emits a status report with explicit scan-result boundaries. Cost: file presence and tool presence are not scan findings.
2. **Run `compliance/stig/scan.sh` locally (rejected).** It would produce large SARIF files, depend on multiple optional tools, and invite a `pass` reading for an informational non-FIPS scan. It would not observe FIPS mode.
3. **Extend `fips-evidence-package-check.py` (rejected).** That checker is an artifact inventory for FP-28; adding process probes there would couple separate slices and obscure the FP-26 boundary.
4. **Attempt a FIPS-cluster STIG scan (deferred).** Blocked: no FIPS cluster, no `fips=1` host, no `kube-bench`, and CI remains blocked by the account billing/spending-limit issue.

## Decisions

- Files: `scripts/fips-stig-scan-readiness-check.py`, `scripts/test-fips-stig-scan-readiness-check.py`, `docs/development/fips-stig-scan-readiness.md`, `Makefile`, `engineering/P0_SPRINT_TRACKER.xlsx.md`, and links from the FIPS deployment guide and evidence-package runbook.
- Required input artifacts: `compliance/stig/kubernetes-v1r12/kube-bench-config.yaml`, `compliance/stig/kubernetes-v1r12/checkov-policies/k8s-stig-policies.yaml`, `compliance/stig/container-v1r8/trivy-policies.yaml`, and `compliance/stig/container-v1r8/hadolint-rules.yaml`.
- Status mapping: missing artifact -> `not_observed`; present but empty artifact -> `fail`; all required artifacts non-empty -> `pass`; scanner binary absent -> `not_observed`; scanner binary present -> `pass`.
- Constant boundary checks: FIPS-mode STIG scan `not_observed`; FIPS-related findings `not_observed`.
- Exit code is 1 only when any check is `fail`; `unknown` and `not_observed` are never upgraded to `pass` and never break the build.

## What's left to the builder

TDD implementation of the checker and tests, runbook and Make wiring, tracker note, fresh verification, fresh-eyes review, and the established push/merge flow.
