# FIPS OSCAL Standalone ID Gate Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Apply the existing CRD-safe check-ID rule to standalone Go and Python OSCAL generation so all three OSCAL paths reject malformed IDs without sanitizing them or claiming live FIPS/CRD validation.

**Architecture:** Move the gate into `fipsOscalBytes` so both CLI paths share `validateFipsEvidenceStatuses`, delete the empty-ID fallback, and mirror the same rule in the Python converter before any output file is written. Documentation states the three-path scope and keeps FP-27 `In Progress`.

**Tech Stack:** Go 1.26.12 stdlib `regexp`, Python 3 stdlib `re`/`sys`, existing Go and Python unittest suites.

**Spec:** `docs/superpowers/specs/2026-12-01-fips-oscal-standalone-id-gate-design.md`

## Global Constraints

- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go floor `1.26.12`; no `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- Go side uses only the existing stdlib `regexp` validator already introduced in `fips_evidence_merge.go`.
- Python side uses only stdlib (`re`, `sys`).
- OSCAL version stays `1.1.3`; status vocabulary stays exactly `pass|fail|unknown|not_observed|not_applicable`.
- Error text must name the offending ID and state that it is not CRD-safe.
- Rejection must occur before output is written; source evidence files are not mutated.
- `unknown` and `not_observed` are never upgraded to `pass`.
- Every report includes verbatim: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- No CRD schema validation, live cluster ingestion, FIPS cluster, mTLS, CAVP, lab, certificate, or complete-system FIPS claim.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.
- FP-27 remains `In Progress`; tracker receives a note only.

## Review Focus

- Standalone Go empty ID must be rejected, never silently rewritten to `check` — pinned in Task 1 `TestFipsEvidenceGenerateRejectsUnsafeCheckIDs` case `""`.
- Standalone Go unsafe IDs (whitespace, slash, colon, leading punctuation, 129 chars) must fail before output is written — pinned in Task 1 `TestFipsEvidenceGenerateRejectsUnsafeCheckIDs`.
- Standalone Go valid 128-char ID must pass and keep `unknown` verbatim — pinned in Task 1 `TestFipsEvidenceGenerateAccepts128CharCheckID`.
- Python converter must reject the same unsafe ID classes before writing output — pinned in Task 2 `test_rejects_unsafe_check_ids` and `test_accepts_128_char_check_id`.
- Runbook/tracker must state three-path coverage without CRD-schema, live-FIPS, or FP-27-completion claims — verified in Task 3 by existing doc-claim and OSCAL suites, with no new source-text guard.

---

### Task 1: Gate standalone Go OSCAL generation

**Files:**
- Modify: `cli/ztactl/cmd/ztactl/fips_evidence_oscal.go:63-71` (gate at start of `fipsOscalBytes`), `:153-156` (remove fallback)
- Modify: `cli/ztactl/cmd/ztactl/fips_evidence_oscal_test.go:1-8` (imports), `:10-56` (helper refactor), after `:56` (new tests)

**Interfaces:**
- Consumes: `validateFipsEvidenceStatuses(path string) error`, `crdSafeCheckID`, `generateFipsOscal(inputPath, outputPath string) error`, `fipsOscalBytes(inputPath string) ([]byte, error)`.
- Produces: `writeStandaloneEvidenceForGenerate(t *testing.T, inPath, id, status string)`; `fipsOscalBytes` rejects malformed IDs for all callers; no `""→"check"` rewrite remains.

- [ ] **Step 1: Write the failing tests**

In `cli/ztactl/cmd/ztactl/fips_evidence_oscal_test.go`, add `errors` and `strings` to imports. Add a helper that writes the existing evidence fixture with a caller-supplied check ID and status:

```go
func writeStandaloneEvidenceForGenerate(t *testing.T, inPath, id, status string) {
	t.Helper()
	// Same fixture as TestFipsEvidenceGenerate, but checks[0].id = id and checks[0].status = status.
}
```

Refactor `TestFipsEvidenceGenerate` to call the helper with `ztactl.build.gofips140` and `pass`. Append:

```go
func TestFipsEvidenceGenerateRejectsUnsafeCheckIDs(t *testing.T) {
	for _, id := range []string{
		"", " ", "tls probe", "tls/probe", "tls:probe", ".tls.probe", strings.Repeat("a", 129),
	} {
		dir := t.TempDir()
		in := filepath.Join(dir, "evidence.json")
		out := filepath.Join(dir, "oscal.json")
		writeStandaloneEvidenceForGenerate(t, in, id, "unknown")
		err := generateFipsOscal(in, out)
		if err == nil || !strings.Contains(err.Error(), "not CRD-safe") {
			t.Fatalf("error for %q = %v, want not CRD-safe", id, err)
		}
		if _, statErr := os.Stat(out); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("output exists for %q: %v", id, statErr)
		}
	}
}

func TestFipsEvidenceGenerateAccepts128CharCheckID(t *testing.T) {
	id := strings.Repeat("a", 128)
	dir := t.TempDir()
	in := filepath.Join(dir, "evidence.json")
	out := filepath.Join(dir, "oscal.json")
	writeStandaloneEvidenceForGenerate(t, in, id, "unknown")
	if err := generateFipsOscal(in, out); err != nil {
		t.Fatalf("generate: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse output: %v", err)
	}
	cd := mergedDoc(t, data)
	components, ok := cd["components"].([]any)
	if !ok {
		t.Fatal("missing components")
	}
	for _, item := range components {
		c := item.(map[string]any)
		if c["title"] == "ztactl" {
			got := propsByName(t, c["props"])["check:"+id+":status"]
			if got != "unknown" {
				t.Fatalf("check status = %v, want unknown", got)
			}
			return
		}
	}
	t.Fatal("ztactl component missing")
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./cli/ztactl/cmd/ztactl -run 'TestFipsEvidenceGenerate(RejectsUnsafeCheckIDs|Accepts128CharCheckID)$' -count=1`

Expected: FAIL because unsafe IDs currently generate output and empty IDs are rewritten.

- [ ] **Step 3: Implement the gate**

At the start of `fipsOscalBytes(inputPath string)`, before `os.ReadFile`, call `validateFipsEvidenceStatuses(inputPath)` and return its error directly. In the check-prop loop, replace the three-line empty-ID fallback with `cid := chk.ID`. Do not sanitize, trim, or rewrite IDs.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./cli/ztactl/... -count=1`

Expected: PASS with all CLI tests.

- [ ] **Step 5: Commit**

```bash
git add cli/ztactl/cmd/ztactl/fips_evidence_oscal.go cli/ztactl/cmd/ztactl/fips_evidence_oscal_test.go
git commit -m "feat(fips): gate standalone OSCAL check IDs"
```

### Task 2: Gate Python OSCAL converter

**Files:**
- Modify: `scripts/fips-evidence-to-oscal.py:8-12` (imports), `:29-71` (`convert` validation), `:105-116` (`main` error path)
- Modify: `scripts/test-fips-evidence-to-oscal.py:1-52` (tests)

**Interfaces:**
- Consumes: `convert(src: dict) -> dict` and CLI `--input/--output` from `scripts/fips-evidence-to-oscal.py`.
- Produces: `ValueError` with "not CRD-safe" text on malformed IDs; CLI exit 1 with no output file; accepted 128-char ID keeps status verbatim.

- [ ] **Step 1: Write the failing tests**

In `scripts/test-fips-evidence-to-oscal.py`, add:

```python
def test_rejects_unsafe_check_ids(self):
    for cid in ("", " ", "tls probe", "tls/probe", "tls:probe", ".tls.probe", "a" * 129):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            src = td / "evidence.json"
            out = td / "oscal.json"
            src.write_text(json.dumps({
                "schemaVersion": 1, "gitSha": "abc123", "profile": "fips",
                "chartVersion": "0.1.8", "disclaimer":
                    "This report records build, deployment, and runtime observations. "
                    "It does not constitute FIPS 140-3 certification of the complete system.",
                "components": [{"name": "ztactl", "status": "pass"}],
                "checks": [{"id": cid, "component": "ztactl", "status": "unknown"}],
                "summary": {"pass": 0, "fail": 0, "unknown": 1, "not_observed": 0, "not_applicable": 0},
            }))
            p = subprocess.run(["python3", str(SCRIPT), "--input", str(src), "--output", str(out)], capture_output=True, text=True)
            self.assertEqual(p.returncode, 1, p.stdout + p.stderr)
            self.assertIn("not CRD-safe", p.stderr)
            self.assertFalse(out.exists())

def test_accepts_128_char_check_id(self):
    cid = "a" * 128
    # Same fixture shape with status "unknown"; assert returncode 0 and
    # props["check:" + cid + ":status"] == "unknown" on component "ztactl".
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `python3 scripts/test-fips-evidence-to-oscal.py -v`

Expected: FAIL because unsafe IDs currently pass and a 129-char ID is not rejected.

- [ ] **Step 3: Implement the gate**

Add `re` and `sys` imports. In `convert`, for each check, set `cid = chk.get("id")`; raise `ValueError(f"check ID {cid!r} is not CRD-safe; expected [A-Za-z0-9][A-Za-z0-9._-]* with length <= 128")` when `cid` is not a string, longer than 128, or fails `re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", cid)`. In `main`, catch `ValueError` from `convert(src)`, print `fips-evidence-to-oscal: {exc}` to stderr, and return 1 before creating the output directory or file.

- [ ] **Step 4: Run tests to verify they pass**

Run: `python3 scripts/test-fips-evidence-to-oscal.py`

Expected: PASS with all converter tests.

- [ ] **Step 5: Commit**

```bash
git add scripts/fips-evidence-to-oscal.py scripts/test-fips-evidence-to-oscal.py
git commit -m "feat(fips): gate Python OSCAL check IDs"
```

### Task 3: Runbook, tracker note, and task verification

**Files:**
- Modify: `docs/development/fips-oscal-evidence.md:21` and `:49` (three-path gate paragraph and limitations)
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md:89` (FP-27 note area)

**Interfaces:**
- Consumes: Task 1 and Task 2 gates.
- Produces: No new code API. Docs state that merge, standalone Go, and Python converter paths reject malformed IDs; no CRD-schema or live-FIPS claim is added.

- [ ] **Step 1: Update the runbook and tracker note**

Replace the existing gate paragraph in `docs/development/fips-oscal-evidence.md` with:

```markdown
Before OSCAL props are built, `ztactl evidence --fips-input`, `ztactl evidence fips generate`, and `scripts/fips-evidence-to-oscal.py` all reject check IDs that are empty, longer than 128 characters, or outside `[A-Za-z0-9][A-Za-z0-9._-]*` as not CRD-safe. Malformed IDs are rejected, not sanitized. This gate covers ID shape only; it does not establish CRD schema validation, live cluster ingestion, or live FIPS-stack evidence.
```

Change the first Limitations bullet to:

```markdown
- FP-27 remains in progress: live FIPS-stack evidence and full CRD-safe ingestion are still pending. All three OSCAL generation paths reject IDs that are empty, longer than 128 characters, or outside `[A-Za-z0-9][A-Za-z0-9._-]*`; no CRD schema validation is claimed.
```

Append to the existing FP-27 note only (status stays `In Progress`):

```markdown
; standalone `ztactl evidence fips generate` and `scripts/fips-evidence-to-oscal.py` now apply the same not-CRD-safe ID rejection with no empty-ID fallback; no CRD schema validation, live FIPS evidence, CRD ingestion, or FP-27 completion is claimed
```

- [ ] **Step 2: Run focused verification**

Run: `python3 scripts/test-fips-evidence-to-oscal.py && python3 scripts/test-fips-oscal-check.py && go test ./cli/ztactl/... -count=1 && python3 scripts/fips-doc-claim-check.py --output /tmp/opencode/fp28-doc-claim.json && git diff --check`

Expected: all commands exit 0; doc-claim check reports no overclaim; no whitespace errors.

- [ ] **Step 3: Commit**

```bash
git add docs/development/fips-oscal-evidence.md engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "docs(fips): document three-path OSCAL ID gate"
```
