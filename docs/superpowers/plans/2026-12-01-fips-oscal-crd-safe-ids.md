# FIPS OSCAL CRD-Safe IDs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reject non-CRD-safe FIPS evidence check IDs before `ztactl evidence --fips-input` builds OSCAL property names, without weakening status vocabulary or implying live FIPS/CRD validation.

**Architecture:** Add a standard-library regexp gate inside `validateFipsEvidenceStatuses`, so every `mergeFipsEvidenceIntoOscal` caller is covered before `fipsOscalBytes` creates `check:<id>:status` properties. Keep the merge additive and status-verbatim; document the gate's input-shape boundary in the OSCAL runbook and leave FP-27 `In Progress`.

**Tech Stack:** Go 1.26.12, Go standard library (`regexp`), existing `go test`, existing Python unittest doc-claim checker.

**Spec:** `docs/superpowers/specs/2026-12-01-fips-oscal-crd-safe-ids-design.md`

## Global Constraints

- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go floor `1.26.12`; no `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- Use only the Go standard library (`regexp`).
- Existing OSCAL version stays `1.1.3`; existing status vocabulary stays exactly `pass|fail|unknown|not_observed|not_applicable`.
- Source files are not mutated by validation; the merge writes only its requested output.
- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Every report includes verbatim: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- No FIPS cluster, FIPS-mode STIG scan, FIPS-related finding, mTLS observation, CAVP result, lab validation, certificate, or complete-system FIPS claim.
- No upstream component is marked FIPS-compliant without vetted vendor attestation.
- FP-27 remains `In Progress`; tracker receives a note only.

## Review Focus

- Empty check ID → reject with a CRD-safe error before OSCAL props are built — pinned in Task 1 `TestMergeFipsEvidenceRejectsUnsafeCheckIDs` case `""`.
- Overlong check ID (129 chars) → reject without truncation — pinned in Task 1 `TestMergeFipsEvidenceRejectsUnsafeCheckIDs` case `strings.Repeat("a", 129)`.
- Leading punctuation/whitespace, slash, colon, or internal space → reject instead of sanitizing — pinned in Task 1 `TestMergeFipsEvidenceRejectsUnsafeCheckIDs` cases `.tls.probe`, `-tls.probe`, `tls/probe`, `tls:probe`, `tls probe`.
- Valid ID containing digit, underscore, hyphen, and dot → merge remains additive and status is copied verbatim — pinned in Task 1 `TestMergeFipsEvidenceAcceptsCrdSafeCheckID`.
- Runbook and tracker must document the gate without claiming CRD schema validation, live FIPS evidence, or completed FP-27 — verified in Task 2 by the existing doc-claim and OSCAL test suites, with no new source-text guard.

---

### Task 1: Go CRD-safe check ID gate

**Files:**
- Modify: `cli/ztactl/cmd/ztactl/fips_evidence_merge.go:17-21` (imports), `:25-31` (package vars), `:56-60` (check validation loop)
- Modify: `cli/ztactl/cmd/ztactl/fips_evidence_merge_test.go:1-8` (imports), `:14-37` (evidence helper), `:117-129` (new tests)

**Interfaces:**
- Consumes: `writeFipsEvidenceForMerge(t *testing.T, dir, status string) string`, `mergeFipsEvidenceIntoOscal(baseJSON []byte, fipsPath string) ([]byte, error)`, `propsByName(t *testing.T, raw any) map[string]any`.
- Produces: `writeFipsEvidenceForMergeWithID(t *testing.T, dir, status, id string) string`; package var `crdSafeCheckID`; `validateFipsEvidenceStatuses(path string) error` now rejects check IDs outside `^[A-Za-z0-9][A-Za-z0-9._-]*$`, empty IDs, and IDs longer than 128 bytes.

- [ ] **Step 1: Write the failing tests**

In `cli/ztactl/cmd/ztactl/fips_evidence_merge_test.go`, add `fmt` and `strings` to imports. Refactor the helper so the existing signature delegates to a new helper:

```go
func writeFipsEvidenceForMerge(t *testing.T, dir, status string) string {
	return writeFipsEvidenceForMergeWithID(t, dir, status, "tls.probe")
}

func writeFipsEvidenceForMergeWithID(t *testing.T, dir, status, id string) string {
	// Same body as the current helper, but use id in the checks[0].id field.
}
```

Append these tests:

```go
func TestMergeFipsEvidenceRejectsUnsafeCheckIDs(t *testing.T) {
	for _, id := range []string{
		"",
		"tls probe",
		"tls/probe",
		"tls:probe",
		".tls.probe",
		"-tls.probe",
		strings.Repeat("a", 129),
	} {
		path := writeFipsEvidenceForMergeWithID(t, t.TempDir(), "not_observed", id)
		_, err := mergeFipsEvidenceIntoOscal([]byte(fipsMergeBase), path)
		if err == nil {
			t.Fatalf("expected error for check ID %q", id)
		}
		want := fmt.Sprintf("check ID %q is not CRD-safe", id)
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q, want substring %q", err, want)
		}
	}
}

func TestMergeFipsEvidenceAcceptsCrdSafeCheckID(t *testing.T) {
	id := "L2_tls-probe.1"
	path := writeFipsEvidenceForMergeWithID(t, t.TempDir(), "unknown", id)
	out, err := mergeFipsEvidenceIntoOscal([]byte(fipsMergeBase), path)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	for _, item := range mergedDoc(t, out)["components"].([]any) {
		c := item.(map[string]any)
		if c["title"] == "tls-endpoint" {
			got := propsByName(t, c["props"])["check:"+id+":status"]
			if got != "unknown" {
				t.Fatalf("check status = %v, want unknown", got)
			}
			return
		}
	}
	t.Fatal("tls-endpoint component missing")
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./cli/ztactl/cmd/ztactl -run 'TestMergeFipsEvidenceRejectsUnsafeCheckIDs$' -count=1`

Expected: FAIL because malformed IDs currently produce OSCAL props. `TestMergeFipsEvidenceAcceptsCrdSafeCheckID` is expected to pass already and is only a regression guard.

- [ ] **Step 3: Implement the gate**

In `cli/ztactl/cmd/ztactl/fips_evidence_merge.go`, add `regexp` to imports and declare:

```go
var crdSafeCheckID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
```

In `validateFipsEvidenceStatuses`, after the existing status check in the `evidence.Checks` loop, reject with this exact error shape:

```go
return fmt.Errorf("check ID %q is not CRD-safe; expected [A-Za-z0-9][A-Za-z0-9._-]* with length <= 128", c.ID)
```

Trigger when `c.ID == "" || len(c.ID) > 128 || !crdSafeCheckID.MatchString(c.ID)`. Do not sanitize, trim, or rewrite the ID.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test ./cli/ztactl/cmd/ztactl -run 'TestMergeFipsEvidence(RejectsUnsafeCheckIDs|AcceptsCrdSafeCheckID)$' -count=1`

Expected: PASS with both new tests.

- [ ] **Step 5: Commit**

```bash
git add cli/ztactl/cmd/ztactl/fips_evidence_merge.go cli/ztactl/cmd/ztactl/fips_evidence_merge_test.go
git commit -m "feat(fips): reject unsafe OSCAL check IDs"
```

### Task 2: Runbook, tracker note, and task verification

**Files:**
- Modify: `docs/development/fips-oscal-evidence.md:19` and `:45-51` (gate paragraph and limitations)
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md:89` (FP-27 note area)

**Interfaces:**
- Consumes: Task 1's `validateFipsEvidenceStatuses` gate and its error text.
- Produces: No new code API. Documentation states that ID shape is checked, full CRD-safe ingestion and live FIPS evidence are not observed.

- [ ] **Step 1: Update the runbook and tracker note**

In `docs/development/fips-oscal-evidence.md`, insert after the OSCAL-version/status paragraph:

```markdown
Before the merge, `ztactl evidence --fips-input` rejects check IDs that are empty, longer than 128 characters, or outside `[A-Za-z0-9][A-Za-z0-9._-]*` as not CRD-safe. Malformed IDs are rejected, not sanitized. This gate covers ID shape only; it does not establish CRD schema validation, live cluster ingestion, or live FIPS-stack evidence.
```

Change the first Limitations bullet to:

```markdown
- FP-27 remains in progress: live FIPS-stack evidence and full CRD-safe ingestion are still pending. Check IDs are now rejected when empty, longer than 128 characters, or outside `[A-Za-z0-9][A-Za-z0-9._-]*`; no CRD schema validation is claimed.
```

In `engineering/P0_SPRINT_TRACKER.xlsx.md`, append to the existing FP-27 note only (leave status `In Progress`):

```markdown
; check IDs are now rejected when empty, over 128 characters, or outside [A-Za-z0-9][A-Za-z0-9._-]* as not CRD-safe; no live FIPS evidence, CRD ingestion, schema validation, or FP-27 completion is claimed
```

- [ ] **Step 2: Run focused verification**

Run: `python3 scripts/test-fips-oscal-check.py && go test ./cli/ztactl/cmd/ztactl -run 'TestMergeFipsEvidence' -count=1 && python3 scripts/fips-doc-claim-check.py --output /tmp/opencode/fp27-doc-claim.json && git diff --check`

Expected: all commands exit 0; doc-claim check reports no overclaim; no whitespace errors.

- [ ] **Step 3: Commit**

```bash
git add docs/development/fips-oscal-evidence.md engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "docs(fips): document CRD-safe OSCAL ID gate"
```
