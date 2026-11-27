# FIPS OSCAL Evidence Wiring Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Wire FIPS evidence into `ztactl evidence` additively, align OSCAL version fields to 1.1.3, and add a validator that rejects status overclaims.

**Architecture:** `fipsOscalBytes` extracts the existing fragment generator into bytes; `mergeFipsEvidenceIntoOscal` appends its components and metadata props to the policy component-definition. Python validator inspects an OSCAL document and emits the standard report shape. Make wires the guard.

**Tech Stack:** Go 1.26 (`encoding/json`, `testing`), Python 3 standard library, GNU Make, Markdown.

**Spec:** `docs/superpowers/specs/2026-11-28-fips-oscal-evidence-design.md`

## Global Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- `oscal-version` is `1.1.3` in every generator; this is a version-field alignment, not a schema-validation claim.
- FP-27 stays `In Progress`; live FIPS-stack evidence remains pending.

## Review Focus

- **Merge overwrites policy evidence** — tests assert original components/props survive and FIPS props are appended.
- **Status upgraded** — tests pin `not_observed` propagation and reject unknown statuses.
- **Version drift** — all four generator sites and their tests pinned to 1.1.3.
- **Guard not run** — Task 3 wires the validator into `make test-fips-scripts`.

---

### Task 1: CLI merge and version alignment

**Files:**
- Modify: `cli/ztactl/cmd/ztactl/fips_evidence_oscal.go`
- Create: `cli/ztactl/cmd/ztactl/fips_evidence_merge.go`
- Create: `cli/ztactl/cmd/ztactl/fips_evidence_merge_test.go`
- Modify: `cli/ztactl/cmd/ztactl/evidence.go`
- Modify: `cli/ztactl/internal/policy/policy.go`
- Modify: `operators/policy-evidence-collector/internal/oscal/generator.go`
- Modify: `operators/policy-evidence-collector/internal/oscal/generator_test.go`

**Interfaces:**
- Consumes: `policy.GenerateEvidence()` JSON and `fips-evidence.json`.
- Produces: `mergeFipsEvidenceIntoOscal(baseJSON []byte, fipsPath string) ([]byte, error)`; error on invalid input/status.
- Produces: `ztactl evidence --fips-input <path> -o <path>`.

- [ ] **Step 1: Write failing Go tests**

Create `cli/ztactl/cmd/ztactl/fips_evidence_merge_test.go` with:

  - `TestMergeFipsEvidencePreservesStatuses`: write a FIPS evidence JSON with `profile: fips`, one component `tls-endpoint` status `not_observed`, one check `tls.probe` status `not_observed`, disclaimer verbatim; call `mergeFipsEvidenceIntoOscal([]byte(base), path)` where `base` is a minimal `{"component-definition":{"metadata":{"oscal-version":"1.1.2","props":[]},"components":[{"title":"policy-base"}]}}`; assert no error, `oscal-version == "1.1.3"`, a component titled `tls-endpoint` exists, `policy-base` still exists, a metadata prop `fips-evidence-disclaimer` equals the disclaimer, and a `tls-endpoint` prop `check:tls.probe:status` equals `not_observed`.
  - `TestMergeFipsEvidenceRejectsUnknownStatus`: same input with check status `definitely-pass`; assert error.
  - `TestMergeFipsEvidenceRejectsInvalidBase`: base `"{}"`; assert error.

Additionally change `operators/policy-evidence-collector/internal/oscal/generator_test.go` expectation from `1.1.2` to `1.1.3` (this test should fail before the version change).

Run: `go test ./cli/ztactl/cmd/ztactl/... ./operators/policy-evidence-collector/internal/oscal/...`
Expected: FAIL (missing symbols and version).

- [ ] **Step 2: Implement the merge and version alignment**

In `cli/ztactl/cmd/ztactl/fips_evidence_oscal.go`:

  - Change `func generateFipsOscal(inputPath, outputPath string) error {` to `func fipsOscalBytes(inputPath string) ([]byte, error) {`; return `nil, err` on read/parse failures; at the end return `append(outBytes, '\n'), nil` instead of writing/printing.
  - Add back a thin `generateFipsOscal(inputPath, outputPath string) error` that calls `fipsOscalBytes`, creates parent dirs, writes the file, prints the path, and returns errors.
  - Change the fragment's `"oscal-version"` to `"1.1.3"`.

Create `cli/ztactl/cmd/ztactl/fips_evidence_merge.go`:

  - `validStatuses` map for `pass`, `fail`, `unknown`, `not_observed`, `not_applicable`.
  - `validateFipsEvidenceStatuses(path string) error`: read/unmarshal `fips-evidence.json` into `fipsEvidenceInput`; reject any component status or check status that is non-empty and outside `validStatuses`; empty statuses are allowed (generator defaults them to `unknown`).
  - `mergeFipsEvidenceIntoOscal(baseJSON []byte, fipsPath string) ([]byte, error)`: call `validateFipsEvidenceStatuses`, `fipsOscalBytes`; unmarshal base and fragment into `map[string]any`; require both to have object `component-definition`; require base to have object `metadata` and array `components`; append fragment components to base components and fragment metadata props to base metadata props; set base metadata `oscal-version` to `1.1.3`; `json.MarshalIndent` + newline.

In `cli/ztactl/cmd/ztactl/evidence.go`: in `RunE`, after `policy.GenerateEvidence()`, if `--fips-input` is non-empty, call `mergeFipsEvidenceIntoOscal([]byte(evidence), fipsInput)` and replace `evidence` with the result; add flag `StringP("fips-input", "", "", "Optional fips-evidence.json to merge into OSCAL evidence")` in `init()`.

Bump `oscal-version` to `1.1.3` in `cli/ztactl/internal/policy/policy.go` and `operators/policy-evidence-collector/internal/oscal/generator.go`.

Run: `go test ./cli/ztactl/cmd/ztactl/... ./operators/policy-evidence-collector/internal/oscal/...`
Expected: PASS.

- [ ] **Step 3: Verify the CLI end-to-end and commit**

```bash
go build -o /tmp/opencode/ztactl-oscal ./cli/ztactl/cmd/ztactl
/tmp/opencode/ztactl-oscal evidence --fips-input scripts/../does-not-exist.json 2>&1 || true
python3 scripts/fips-evidence-report.py --build-report dist/fips-build-report.json --image-inventory dist/fips-image-inventory.json --output /tmp/opencode/fips-evidence.json --profile fips --chart-version 0.0.0-dev
/tmp/opencode/ztactl-oscal evidence --fips-input /tmp/opencode/fips-evidence.json --output /tmp/opencode/merged-oscal.json
python3 -c 'import json; d=json.load(open("/tmp/opencode/merged-oscal.json")); cd=d["component-definition"]; assert cd["metadata"]["oscal-version"]=="1.1.3"; print(len(cd["components"]), "components")'
git add cli/ztactl/cmd/ztactl/fips_evidence_oscal.go cli/ztactl/cmd/ztactl/fips_evidence_merge.go cli/ztactl/cmd/ztactl/fips_evidence_merge_test.go cli/ztactl/cmd/ztactl/evidence.go cli/ztactl/internal/policy/policy.go operators/policy-evidence-collector/internal/oscal/generator.go operators/policy-evidence-collector/internal/oscal/generator_test.go
git commit -m "feat(fips): merge FIPS evidence into ztactl OSCAL output"
```

---

### Task 2: Python converter alignment and OSCAL validator

**Files:**
- Modify: `scripts/fips-evidence-to-oscal.py`
- Modify: `scripts/test-fips-evidence-to-oscal.py`
- Create: `scripts/fips-oscal-check.py`
- Create: `scripts/test-fips-oscal-check.py`

**Interfaces:**
- Consumes: an OSCAL component-definition JSON document.
- Produces: `python3 scripts/fips-oscal-check.py --input <oscal.json> --output <report.json>`; exits 1 iff any status is `fail`.
- Produces: test runner consumed by Task 3's Make wiring.

- [ ] **Step 1: Write failing tests**

In `scripts/test-fips-evidence-to-oscal.py`, add `self.assertEqual(cd["metadata"]["oscal-version"], "1.1.3")` after `cd = d["component-definition"]`.

Create `scripts/test-fips-oscal-check.py` with `unittest`, `json`, `subprocess`, `sys`, `tempfile`, `pathlib`. Define `ROOT`, `CHECKER`, `DISCLAIMER` verbatim, `STATUSES`, and a helper `valid_doc()` returning a minimal component-definition with `oscal-version: 1.1.3`, a disclaimer prop, one component with props `fips-status=not_observed`, and one `check:tls.probe:status=not_observed`. Helper `run_check(tmp, doc=None, raw=None)` writes either `doc` JSON or raw text to `tmp/oscal.json`, invokes `CHECKER --input ... --output ...`, returns `(proc, report_or_None)`.

Write seven test methods:

  - `test_valid_doc_passes`: valid doc; exit `0`, all checks `pass`.
  - `test_missing_input_is_not_observed`: no file; exit `0`; `oscal.shape.document` is `not_observed`.
  - `test_malformed_input_fails`: raw `"{"`; exit `1`; shape check `fail`.
  - `test_wrong_oscal_version_fails`: version `1.1.2`; `oscal.version.declared` is `fail`.
  - `test_unknown_status_fails`: component prop `fips-status=definitely-pass`; `oscal.status.vocabulary` is `fail`.
  - `test_overclaim_fails`: add prop `summary:claim` with value `"FIPS 140-3 certified system"`; `oscal.claims.overclaim` is `fail`.
  - `test_report_shape`: valid doc; `schemaVersion == 1`, `disclaimer == DISCLAIMER`, `set(summary) == set(STATUSES)`, every check has keys `id/level/expected/observed/status`.

Run: `python3 scripts/test-fips-evidence-to-oscal.py && python3 scripts/test-fips-oscal-check.py`
Expected: FAIL (converter version and checker missing).

- [ ] **Step 2: Implement converter alignment and validator**

In `scripts/fips-evidence-to-oscal.py`, change `"oscal-version": "1.1.2"` to `"1.1.3"`.

Create `scripts/fips-oscal-check.py`:

- Docstring: "Read-only validation of a generated OSCAL evidence document. This script does not validate against the OSCAL schema or certify the system."
- `DISCLAIMER` verbatim; `STATUSES` tuple; `VALID = {"pass", "fail", "unknown", "not_observed", "not_applicable"}`.
- `argparse`: `--input` required, `--output` required.
- `load_doc(path)` → `(status, observed, doc_or_None)`: missing/unreadable → `not_observed`; blank/invalid JSON/non-dict/missing `component-definition` object → `fail`; otherwise `pass`.
- Four checks:
  1. `oscal.shape.document` — uses `load_doc`.
  2. `oscal.version.declared` — `pass` iff metadata `oscal-version == "1.1.3"`, `fail` otherwise, `not_observed` when no doc.
  3. `oscal.status.vocabulary` — collect every prop value whose name is `fips-status`, `check:*:status`, or `fips-check:*:status`; `fail` if any value outside `VALID`, `pass` if all valid, `not_observed` when no doc.
  4. `oscal.claims.overclaim` — serialize doc to JSON and `fail` if it contains any of `"FIPS 140-3 certified system"`, `"CAVP tests pass"`, `"all pods Ready"`, `"STIG scan passed"`; otherwise `pass`/`not_observed`.
- Report shape mirrors other checkers; write JSON `indent=2` + newline with parent dirs; exit `1` iff any `fail`.

Run: `python3 scripts/test-fips-evidence-to-oscal.py && python3 scripts/test-fips-oscal-check.py`
Expected: PASS — 1 and 7 tests.

- [ ] **Step 3: Commit**

```bash
git add scripts/fips-evidence-to-oscal.py scripts/test-fips-evidence-to-oscal.py scripts/fips-oscal-check.py scripts/test-fips-oscal-check.py
git commit -m "feat(fips): validate generated OSCAL evidence and align version"
```

---

### Task 3: Runbook, wiring, tracker, and verification

**Files:**
- Create: `docs/development/fips-oscal-evidence.md`
- Modify: `Makefile`
- Modify: `docs/operations/fips-deployment-guide.md`
- Modify: `scripts/test-fips-oscal-check.py`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Consumes: CLI merge, Python validator and tests from Tasks 1–2.
- Produces: `make test-fips-scripts` runs the guard; FP-27 notes updated without a completion claim.

- [ ] **Step 1: Add the runbook guard test (RED)**

Add `test_runbook_guards` to `scripts/test-fips-oscal-check.py`: assert `RUNBOOK = ROOT / "docs/development/fips-oscal-evidence.md"` exists, text contains `DISCLAIMER`, `"1.1.3"`, `"not_observed"`, and `"schema"`, and does not contain `"FIPS 140-3 certified system"`, `"CAVP tests pass"`, `"all pods Ready"`, or `"schema validated"`. Run the test; expect FAIL.

- [ ] **Step 2: Write the runbook**

Create `docs/development/fips-oscal-evidence.md` with level-2 sections `## Purpose`, `## Generate`, `## Validate`, `## Limitations`. Content:

- Purpose: FP-27 asks for OSCAL evidence in FIPS mode; the CLI can now merge a FIPS evidence artifact additively. Link `../operations/fips-deployment-guide.md` and `fips-evidence-package.md`.
- Generate: show `ztactl evidence --fips-input dist/fips-evidence.json -o dist/oscal-evidence.json` and `make fips-evidence-oscal` for the standalone fragment; state statuses are copied verbatim and `unknown`/`not_observed` are never upgraded.
- Validate: show `python3 scripts/fips-oscal-check.py --input dist/oscal-evidence.json --output dist/fips-oscal-check.json`; describe four check IDs and five statuses; state the check inspects structure only and is not OSCAL schema validation (use the word `schema`).
- Limitations: no live FIPS-stack evidence, no CAVP result, no lab/certificate claim; FP-27 stays in progress with CRD-safe ingestion and live validation pending; verbatim disclaimer on its own line at the end.
- Avoid all phrases forbidden by the guard test.

Run: `python3 scripts/test-fips-oscal-check.py`; expect all eight tests PASS.

- [ ] **Step 3: Wire and link**

Add `@python3 scripts/test-fips-oscal-check.py` to `test-fips-scripts` immediately after `@python3 scripts/test-fips-evidence-package-check.py`. In `docs/operations/fips-deployment-guide.md` `## Pending work and limitations`, add a sentence linking `../development/fips-oscal-evidence.md`.

Verify: `make fips-evidence-oscal && python3 scripts/fips-oscal-check.py --input dist/fips-evidence.oscal.json --output dist/fips-oscal-check.json` exits 0, and the report has no `fail`.

- [ ] **Step 4: Update the tracker**

Change only the FP-27 row: notes append `Additive CLI merge of fips-evidence.json into ztactl OSCAL output; OSCAL version fields aligned to 1.1.3; read-only structural validator added; no schema validation claim; live FIPS-stack evidence still pending`. Keep status `In Progress` and acceptance unchanged. Leave FP-26/FP-28 unchanged.

- [ ] **Step 5: Verify the whole branch**

Run: `bash -c 'python3 scripts/test-fips-oscal-check.py && python3 scripts/test-fips-evidence-to-oscal.py && python3 scripts/test-fips-evidence-package-check.py && python3 scripts/test-fips-deploy-plan.py && python3 scripts/test-fips-cavp-readiness-check.py && python3 scripts/test-fips-kind-readiness-check.py && python3 scripts/test-fips-deployment-guide.py && make test-fips-scripts && make test-unit && cargo test --manifest-path cedar-evaluator/Cargo.toml && python3 scripts/test-fips-image-inventory.py && python3 scripts/test-fips-evidence-report.py && git diff --check'`
Expected: all green.

- [ ] **Step 6: Commit**

```bash
git add docs/development/fips-oscal-evidence.md Makefile docs/operations/fips-deployment-guide.md scripts/test-fips-oscal-check.py engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "docs(fips): add OSCAL evidence runbook and wire validator"
```
