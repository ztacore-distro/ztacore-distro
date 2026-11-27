# FIPS Documentation Claim Audit Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a read-only audit of FIPS claims and deprecated crypto guidance in user-facing docs, fix the drift it finds, and keep FP-30 at Not Started.

**Architecture:** A Python CLI scans README plus `docs/**/*.md` (excluding `docs/superpowers/`), emitting a five-status JSON report over claim phrases, deprecated crypto prescriptions, verbatim disclaimers, and status vocabulary. Python unittests build temporary doc roots so both clean and violating trees are covered; a runbook and Make wiring make the guard repeatable.

**Tech Stack:** Python 3 standard library, GNU Make, Markdown.

**Spec:** `docs/superpowers/specs/2026-11-28-fips-doc-claim-audit-design.md`

## Global Constraints

- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Exit 1 only on `fail`; `unknown` and `not_observed` never fail the guard.
- Read-only checker: writes only its JSON report; no doc mutation, no cluster/lab interaction.
- No GA, certification, CAVP, lab, full-system, or cluster-readiness claim.

## Review Focus

- **Prohibition mistaken for prescription** — a doc that says "Do not use deprecated `GOEXPERIMENT=boringcrypto`" must not be reported as stale guidance; Task 1 test `test_prohibition_context_allowed`.
- **Honest negative statements flagged as overclaims** — "not marked FIPS-compliant" must not fail; Task 1 `test_clean_docs_pass` includes such a line.
- **Empty doc tree** — must be `not_observed`, not `pass` and not `fail`; Task 1 `test_missing_root_is_not_observed`.
- **FIPS runbook without verbatim disclaimer** — must fail even if it has a paraphrase; Task 1 `test_missing_disclaimer_fails`.
- **Out-of-vocabulary status inside docs** — must fail; Task 1 `test_invalid_status_in_doc_fails`.

---

### Task 1: Read-only documentation claim checker

**Files:**
- Create: `scripts/fips-doc-claim-check.py`
- Create: `scripts/test-fips-doc-claim-check.py`

**Interfaces:**
- Consumes: repo root path (`--root`, default parent of `scripts/`) and `--output` report path.
- Produces: `python3 scripts/fips-doc-claim-check.py --root <dir> --output <report.json>`; exit 1 iff any check is `fail`.
- Produces: report with `schemaVersion`, verbatim `disclaimer`, `checks` (`id`, `level`, `expected`, `observed`, `status`), and `summary` over the five statuses.
- Produces: check IDs `docs.coverage.present`, `docs.claims.overclaim`, `docs.crypto.deprecated-guidance`, `docs.disclaimer.fips-runbooks`, `docs.status.vocabulary`.

- [ ] **Step 1: Write the failing tests**

Create `scripts/test-fips-doc-claim-check.py` with `unittest`, `json`, `subprocess`, `sys`, `tempfile`, `pathlib`. Define `ROOT`, `CHECKER = ROOT / "scripts" / "fips-doc-claim-check.py"`, `RUNBOOK = ROOT / "docs/development/fips-doc-claim-audit.md"`, verbatim `DISCLAIMER`, `STATUSES`, and helpers:

```python
def make_root(tmp, docs):
    root = Path(tmp)
    for rel, text in docs.items():
        path = root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")
    return root


def run_check(root):
    report_path = Path(root) / "report.json"
    proc = subprocess.run(
        [sys.executable, str(CHECKER), "--root", str(root), "--output", str(report_path)],
        capture_output=True, text=True,
    )
    report = json.loads(report_path.read_text(encoding="utf-8")) if report_path.is_file() else None
    return proc, report


def status_of(report, check_id):
    return next(c["status"] for c in report["checks"] if c["id"] == check_id)
```

Test methods:

- `test_clean_docs_pass`: root with `README.md` ("No upstream component is marked FIPS-compliant without vendor attestation.") and `docs/development/fips-build.md` ("Do not use deprecated `GOEXPERIMENT=boringcrypto`; use `GOFIPS140=v1.26.0`." plus `DISCLAIMER` on its own line); assert exit 0 and no check is `fail`.
- `test_overclaim_fails`: `README.md` containing "FIPS 140-3 certified system"; assert exit 1 and `docs.claims.overclaim` is `fail`.
- `test_stale_boringcrypto_fails`: `docs/architecture/ironbank-base-image-decisions.md` containing "add `GOEXPERIMENT=boringcrypto` in FP-02"; assert `docs.crypto.deprecated-guidance` is `fail`.
- `test_prohibition_context_allowed`: `docs/development/fips-build.md` containing "Never ship `GODEBUG=fips140=only`." plus `DISCLAIMER`; assert `docs.crypto.deprecated-guidance` is not `fail`.
- `test_missing_disclaimer_fails`: `docs/operations/fips-kind-cluster.md` with a paraphrased disclaimer ("They do not constitute FIPS 140-3 certification of the complete system.") and no verbatim line; assert `docs.disclaimer.fips-runbooks` is `fail`.
- `test_invalid_status_in_doc_fails`: `docs/operations/fips-deploy-plan.md` containing a fenced ```json block with `"status": "green"` plus `DISCLAIMER`; assert `docs.status.vocabulary` is `fail`.
- `test_report_shape`: clean root; assert `report["schemaVersion"] == 1`, `report["disclaimer"] == DISCLAIMER`, `set(report["summary"]) == set(STATUSES)`, and every check has keys `id`, `level`, `expected`, `observed`, `status`.
- `test_missing_root_is_not_observed`: empty root; assert exit 0, `docs.coverage.present` is `not_observed`, and no check is `pass`.
- [ ] **Step 2: Run the tests to verify RED**

Run: `python3 scripts/test-fips-doc-claim-check.py`
Expected: FAIL (checker missing).

- [ ] **Step 3: Implement the checker**

Create `scripts/fips-doc-claim-check.py`:

- Docstring: "Read-only audit of FIPS claims in user-facing documentation. This script does not certify the system or validate cluster evidence."
- Constants: verbatim `DISCLAIMER`; `STATUSES` tuple; `VALID` set of the five statuses; `OVERCLAIM_PHRASES` = ("FIPS 140-3 certified system", "FIPS validated system", "CAVP vectors passed", "STIG scan passed", "all pods are Ready", "FIPS GA status achieved"); `DEPRECATED_PATTERNS` = ("GOEXPERIMENT=boringcrypto", "-tags=boringcrypto", "GODEBUG=fips140=on", "GODEBUG=fips140=only"); `PROHIBITION_FILES` = {"docs/development/fips-build.md", "docs/operations/fips-runtime-validation.md"} (these docs explicitly prohibit the patterns); `FIPS_RUNBOOK_RE = re.compile(r"docs/(development|operations)/fips-[^/]+\.md$")`; `STATUS_RE = re.compile(r'"status"\s*:\s*"([^"]+)"')`.
- `scan_docs(root)` → list of `(relative_posix_path, text)`: include `README.md` if present and every `docs/**/*.md` whose relative path does not start with `docs/superpowers/`; use `rglob("*.md")` and skip unreadable files with `not_observed` handled at the check level.
- Checks, each returning `(status, observed)`:
  - `docs.coverage.present`: `pass` with count if docs found, else `not_observed` "no documentation found".
  - `docs.claims.overclaim`: `fail` listing `file:phrase` for every phrase occurrence (case-sensitive); `pass` "no forbidden claim phrases observed" when docs exist; `not_observed` when no docs.
  - `docs.crypto.deprecated-guidance`: `fail` listing `file:pattern` for every deprecated pattern in a file whose relative path is not in `PROHIBITION_FILES`; `pass` otherwise; `not_observed` when no docs.
  - `docs.disclaimer.fips-runbooks`: `pass` if every matching FIPS runbook contains `DISCLAIMER` verbatim; `fail` listing files that do not; `not_observed` when no FIPS runbooks found.
  - `docs.status.vocabulary`: collect `STATUS_RE` matches across docs; `fail` listing out-of-vocabulary values; `pass` with match count when all valid; `not_observed` when no matches.
- Build the same report shape as `scripts/fips-oscal-check.py` (level `L1` for every check), write JSON with `indent=2` plus newline to `--output` (create parent dirs), and return 1 iff `summary["fail"]`.

- [ ] **Step 4: Run the tests to verify GREEN**

Run: `python3 scripts/test-fips-doc-claim-check.py`
Expected: PASS (8 tests).

- [ ] **Step 5: Commit**

```bash
git add scripts/fips-doc-claim-check.py scripts/test-fips-doc-claim-check.py
git commit -m "feat(fips): audit documentation claims and crypto guidance"
```

---

### Task 2: Fix the drift found by the checker

**Files:**
- Modify: `docs/architecture/ironbank-base-image-decisions.md`
- Modify: `docs/operations/fips-runtime-validation.md`

**Interfaces:**
- Consumes: checker from Task 1.
- Produces: `python3 scripts/fips-doc-claim-check.py --output dist/fips-doc-claim-check.json` exits 0 on the real repo.

- [ ] **Step 1: Demonstrate the real-repo failure (RED)**

```bash
python3 scripts/fips-doc-claim-check.py --output /tmp/opencode/fips-doc-claim-before.json || true
python3 -c 'import json; d=json.load(open("/tmp/opencode/fips-doc-claim-before.json")); print({c["id"]: c["status"] for c in d["checks"]})'
```

Expected: `docs.crypto.deprecated-guidance: fail` (three stale `GOEXPERIMENT=boringcrypto` lines in the Iron Bank decision doc) and `docs.disclaimer.fips-runbooks: fail` (paraphrased disclaimer in `fips-runtime-validation.md`).

- [ ] **Step 2: Correct the stale FIPS guidance**

In `docs/architecture/ironbank-base-image-decisions.md`, change only the three FIPS-specific statements:

- The "Current state of ztacore-owned images" paragraph: replace the claim that FIPS validation comes from `GOEXPERIMENT=boringcrypto` with the native Go FIPS module path (`GOFIPS140=v1.26.0`, Go >= 1.26.12, FP-02, `make build-fips`), and state that no system-FIPS claim is made for the image.
- The `ztacore operators + ztactl` table row: build changes become `native Go FIPS module via make build-fips`; verification becomes `make verify-fips confirms module version and runtime probe`.
- The `SPIRE server/agent/controller/CSI/OIDC` table row: build changes become `native Go FIPS-linked upstream builds where available; capability unknown pending vendor attestation`.

Do not change `[CONFIRM]` placeholders, base-image choices, or unrelated Iron Bank decisions.

In `docs/operations/fips-runtime-validation.md`, add the verbatim `DISCLAIMER` on its own line in the `## Limitations` section, immediately after the existing "- **Not certification**" bullet.

- [ ] **Step 3: Verify GREEN**

```bash
python3 scripts/fips-doc-claim-check.py --output /tmp/opencode/fips-doc-claim-after.json
python3 -c 'import json; d=json.load(open("/tmp/opencode/fips-doc-claim-after.json")); print({c["id"]: c["status"] for c in d["checks"]})'
```

Expected: exit 0; no check is `fail`.

- [ ] **Step 4: Commit**

```bash
git add docs/architecture/ironbank-base-image-decisions.md docs/operations/fips-runtime-validation.md
git commit -m "docs(fips): replace stale boringcrypto guidance with native Go FIPS"
```

---

### Task 3: Runbook, wiring, tracker, and whole-branch verification

**Files:**
- Create: `docs/development/fips-doc-claim-audit.md`
- Modify: `Makefile`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`
- Test: `scripts/test-fips-doc-claim-check.py`

**Interfaces:**
- Consumes: checker and tests from Tasks 1–2.
- Produces: `make test-fips-scripts` runs the guard; FP-30 notes updated without changing its status.

- [ ] **Step 1: Add the runbook guard test (RED)**

Add `RUNBOOK` to the test constants and this method to `FipsDocClaimCheckTests`:

```python
def test_runbook_guards(self):
    self.assertTrue(RUNBOOK.is_file(), "missing documentation claim audit runbook")
    text = RUNBOOK.read_text(encoding="utf-8")
    for phrase in (DISCLAIMER, "not_observed", "boringcrypto"):
        self.assertIn(phrase, text)
    for phrase in ("FIPS 140-3 certified system", "STIG scan passed"):
        self.assertNotIn(phrase, text)
```

Run: `python3 scripts/test-fips-doc-claim-check.py`; expected: FAIL on "missing documentation claim audit runbook".

- [ ] **Step 2: Write the runbook**

Create `docs/development/fips-doc-claim-audit.md` with level-2 sections `## Purpose`, `## Validate`, `## Limitations`:

- Purpose: FP-30 asks for docs that reflect FIPS status; this checker audits user-facing docs/README for overclaims and deprecated crypto guidance without asserting GA status. Link `fips-build.md` and `../operations/fips-deployment-guide.md`.
- Validate: show `python3 scripts/fips-doc-claim-check.py --output dist/fips-doc-claim-check.json`; describe the five check IDs and the five statuses; state that files explicitly prohibiting deprecated patterns are allowlisted and that the audit is read-only.
- Limitations: no FIPS GA, certification, CAVP, lab, full-system, or cluster claim; FP-30 stays Not Started pending FP-28; end with the verbatim `DISCLAIMER` on its own line.
- Do not include the strings "FIPS 140-3 certified system" or "STIG scan passed".

Run: `python3 scripts/test-fips-doc-claim-check.py`; expected: all 9 tests PASS (8 from Task 1 plus the runbook guard).

- [ ] **Step 3: Wire and update the tracker**

Add `@python3 scripts/test-fips-doc-claim-check.py` to the `test-fips-scripts` target immediately after `@python3 scripts/test-fips-oscal-check.py`. In the FP-30 row only, append to Notes: `Read-only docs claim/drift audit added; stale boringcrypto guidance in Iron Bank decision doc corrected; GA status docs update still pending FP-28`. Keep status `Not Started` and acceptance unchanged.

- [ ] **Step 4: Verify the whole branch**

```bash
bash -c 'python3 scripts/test-fips-doc-claim-check.py && python3 scripts/test-fips-oscal-check.py && python3 scripts/test-fips-evidence-to-oscal.py && python3 scripts/test-fips-evidence-package-check.py && make test-fips-scripts && make test-unit && cargo test --manifest-path cedar-evaluator/Cargo.toml && python3 scripts/test-fips-image-inventory.py && python3 scripts/test-fips-evidence-report.py && git diff --check'
```

Expected: all green.

- [ ] **Step 5: Commit**

```bash
git add docs/development/fips-doc-claim-audit.md Makefile engineering/P0_SPRINT_TRACKER.xlsx.md scripts/test-fips-doc-claim-check.py
git commit -m "docs(fips): add documentation claim audit runbook and wire guard"
```
