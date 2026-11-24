# FIPS Owned-Component Runtime Markers Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Add observable FIPS runtime/build markers for ZTA Core-owned components (`ztactl`, three operators) and emit a machine-readable FIPS build report, establishing L0/L2 evidence primitives from the FIPS runtime validation design.

**Status:** Implemented and verified on 2026-11-24 on `feat/fips-owned-runtime-markers`. Core deliverables present in tree (`ztactl` FIPS JSON/human version markers, operator `fipsstatus` startup markers, `scripts/fips-build-report.sh`, Makefile/CI wiring, `docs/development/fips-build.md`); `dist/fips-build-report.json` generated locally (gitignored). Follow-up hardening applied for false-positive smoke checks and `goFips140` reporting.

**Architecture:** Use Go stdlib `crypto/fips140` to report `Enabled()` and `Version()` at operator startup and in `ztactl version --json`. Keep behavior additive: standard builds still run normally. Extend Makefile/CI to emit a `dist/fips-build-report.json` for FIPS builds containing toolchain, GOFIPS140 build setting, and binary checksums.

**Tech Stack:** Go 1.26.12+, `crypto/fips140`, Cobra CLI, controller-runtime, GNU Make, Bash, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md` (Sections 1, 2 owned components, 4 evidence model, 5 CI workflow, rollout items 2 and 4 partial).

## Global Constraints

- Toolchain floor: Go **1.26.12** — Go Cryptographic Module v1.26.0 (CMVP cert #5581) is only complete from that release; earlier 1.26.x links an earlier iteration.
- FIPS module version pinned verbatim to `v1.26.0`; no `latest`, `inprocess`, or `certified` aliases.
- `GOFIPS140` is a **build-time** setting. Do not add `GODEBUG=fips140=on` to production images; it is only for audit testing.
- `GODEBUG=fips140=only` is a **test-only** mode (crashes by design) and must never reach a shipped image.
- The legacy `-tags=boringcrypto` / `GOEXPERIMENT=boringcrypto` path is unsupported and incompatible with native mode; do not introduce it.
- Standard builds must remain standard: no FIPS build settings in `bin/manager`, `bin/ztactl`, or their CI artifacts.
- Evidence must be honest: report observed facts only; never claim whole-system FIPS 140-3 certification.

## Review Focus

- **Standard binary reports FIPS disabled without crashing** — `ztactl version --json` and operator startup must work when `fips140.Enabled()` is false; test: build/run standard binary and assert `fipsEnabled=false` and no panic.
- **FIPS binary reports exact module version** — runtime marker must include `fips140.Version()` and build report must include exact `GOFIPS140=v1.26.0`; test: FIPS-built probe/binary reports `v1.26.0`, not just true.
- **No GODEBUG/FIPS-only in production paths** — runtime marker code must not set `GODEBUG` or require `fips140=only`; test: grep production code for `GODEBUG=fips140`.
- **Build report is machine-readable and tied to artifacts** — JSON schema fields stable, includes checksums and GOFIPS140 setting; test: script produces valid JSON with required keys for known binaries.
- **Additive CLI behavior** — existing `ztactl version` human output remains compatible; `--json` is additive; test: existing version command still prints version/commit/date/built by.

---

### Task 1: `ztactl version` FIPS-aware JSON output

**Files:**
- Modify: `cli/ztactl/cmd/ztactl/version.go`
- Modify: `cli/ztactl/cmd/ztactl/main.go` (only if needed for build vars; prefer no change)
- Test: `cli/ztactl/cmd/ztactl/version_test.go`

**Interfaces:**
- Consumes: existing package vars `version`, `commit`, `date`, `builtBy` in `package main`.
- Produces: `ztactl version` keeps existing human-readable lines; `ztactl version --json` prints a JSON object with fields `version`, `commit`, `date`, `builtBy`, `goVersion`, `fipsEnabled`, `fipsVersion`.

- [x] **Step 1: Write the failing test**

```go
func TestVersionCommandJSON(t *testing.T) {
	cmd := newVersionCmd("1.2.3", "abc", "2026-11-22T00:00:00Z", "test")
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json: %v\n%s", err, out.String())
	}
	if got["version"] != "1.2.3" || got["fipsEnabled"] != false {
		t.Fatalf("unexpected output: %#v", got)
	}
	if _, ok := got["goVersion"]; !ok {
		t.Fatalf("missing goVersion: %#v", got)
	}
}
```

- [x] **Step 2: Run test to verify it fails**

Run: `cd cli/ztactl && go test ./cmd/ztactl -run TestVersionCommandJSON -v`
Expected: FAIL because `newVersionCmd`/`--json` does not exist yet.

- [x] **Step 3: Implement minimal version command**

In `cli/ztactl/cmd/ztactl/version.go`, add:

```go
type versionInfo struct {
	Version     string `json:"version"`
	Commit      string `json:"commit"`
	Date        string `json:"date"`
	BuiltBy     string `json:"builtBy"`
	GoVersion   string `json:"goVersion"`
	FIPSEnabled bool   `json:"fipsEnabled"`
	FIPSVersion string `json:"fipsVersion,omitempty"`
}

func newVersionCmd(version, commit, date, builtBy string) *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{Use: "version", Short: "Print version information"}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output version information as JSON")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		info := versionInfo{
			Version: version, Commit: commit, Date: date, BuiltBy: builtBy,
			GoVersion: runtime.Version(), FIPSEnabled: fips140.Enabled(), FIPSVersion: fips140.Version(),
		}
		if jsonOut { return json.NewEncoder(cmd.OutOrStdout()).Encode(info) }
		fmt.Fprintf(cmd.OutOrStdout(), "ztactl version %s\n  commit: %s\n  date: %s\n  built by: %s\n  fips: %t", info.Version, info.Commit, info.Date, info.BuiltBy, info.FIPSEnabled)
		if info.FIPSVersion != "" { fmt.Fprintf(cmd.OutOrStdout(), " (%s)", info.FIPSVersion) }
		fmt.Fprintln(cmd.OutOrStdout())
		return nil
	}
	return cmd
}
```

Wire `root.go` to use `newVersionCmd(...)` or keep package vars but avoid global mutable command state in tests. Prefer passing build info into command constructor.

- [x] **Step 4: Run tests to verify they pass**

Run: `cd cli/ztactl && go test ./cmd/ztactl -run TestVersionCommandJSON -v`
Expected: PASS.

- [x] **Step 5: Commit**

```bash
git add cli/ztactl/cmd/ztactl/version.go cli/ztactl/cmd/ztactl/version_test.go cli/ztactl/cmd/ztactl/root.go
git commit -m "feat(ztactl): add FIPS fields to version output"
```

### Task 2: Operator startup FIPS runtime markers

**Files:**
- Create: `operators/classification-labeler/internal/fipsstatus/status.go`
- Create: `operators/classification-labeler/internal/fipsstatus/status_test.go`
- Create: `operators/policy-evidence-collector/internal/fipsstatus/status.go`
- Create: `operators/policy-evidence-collector/internal/fipsstatus/status_test.go`
- Create: `operators/spire-trust-bundle-sync/internal/fipsstatus/status.go`
- Create: `operators/spire-trust-bundle-sync/internal/fipsstatus/status_test.go`
- Modify: `operators/classification-labeler/cmd/manager/main.go`
- Modify: `operators/policy-evidence-collector/cmd/manager/main.go`
- Modify: `operators/spire-trust-bundle-sync/cmd/manager/main.go`

**Interfaces:**
- Consumes: Go stdlib `crypto/fips140`.
- Produces: `fipsstatus.Fields() []any` in each operator module returns stable log key/value pairs `fips.enabled`, `fips140.Enabled()`, `fips.version`, `fips140.Version()`; each manager logs them at startup before `starting manager`.

- [x] **Step 1: Write the failing test**

In `operators/classification-labeler/internal/fipsstatus/status_test.go`, assert `Fields()` length is 4, keys are `fips.enabled` and `fips.version`, and enabled value is a bool.

- [x] **Step 2: Run test to verify it fails**

Run: `cd operators/classification-labeler && go test ./internal/fipsstatus -v`
Expected: FAIL (package missing).

- [x] **Step 3: Implement helper and wire startup logs**

Create identical `fipsstatus` package in each operator module (modules are separate; no cross-module import). In each `cmd/manager/main.go`, add `crypto/fips140` or `fipsstatus` import and log before startup:

```go
setupLog.Info("FIPS runtime status", fipsstatus.Fields()...)
```

No GODEBUG, no behavior change for standard builds.

- [x] **Step 4: Run tests**

Run: `make test`
Expected: PASS.

- [x] **Step 5: Commit**

```bash
git add operators/*/cmd/manager/main.go operators/*/internal/fipsstatus
git commit -m "feat(operators): log FIPS runtime status at startup"
```

### Task 3: FIPS build report artifact

**Files:**
- Create: `scripts/fips-build-report.sh`
- Modify: `Makefile`
- Modify: `.github/workflows/ci.yaml`
- Test: shell/script smoke via `bash -n` and a temp-dir run

**Interfaces:**
- Consumes: FIPS binaries in `bin/fips/` and `operators/*/bin/fips/`; `go version -m`.
- Produces: `dist/fips-build-report.json` with `schemaVersion`, `generatedAt`, `gitSha`, `goVersion`, `fipsModuleVersion`, `binaries[]` (`path`, `sha256`, `goFips140`).

- [x] **Step 1: Write a failing smoke test/script invocation**

Add a Make target test or manual check in plan: run script against temp fake binaries? Prefer simple: script exits nonzero if no binaries found; test by running after `make build-fips`.

- [x] **Step 2: Implement script**

Script uses `set -euo pipefail`, finds binaries, extracts GOFIPS140 via `go version -m`, computes sha256, emits JSON with python3 or jq if available; use python3 for portability in CI. Fail if GOFIPS140 missing or not exact `v1.26.0`.

- [x] **Step 3: Wire Makefile/CI**

Add `fips-build-report` target depending on `build-fips`; call in CI build-fips job and upload `dist/fips-build-report.json` in `fips-artifacts`.

- [x] **Step 4: Verify**

Run: `make build-fips && bash scripts/fips-build-report.sh dist/fips-build-report.json`
Expected: JSON file created; contains all four FIPS binaries and `fipsModuleVersion":"v1.26.0"`.

- [x] **Step 5: Commit**

```bash
git add scripts/fips-build-report.sh Makefile .github/workflows/ci.yaml
git commit -m "feat: emit machine-readable FIPS build report"
```

### Task 4: Documentation and tracker alignment

**Files:**
- Create: `docs/development/fips-build.md`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Consumes: implemented behavior from Tasks 1-3.
- Produces: developer doc for build-time FIPS mode and runtime markers; tracker notes for FP-06-09 pointing at design/first slice.

- [x] **Step 1: Write doc**

Document `GOFIPS140` build-time setting, `make build-fips`, `make verify-fips`, `make audit-crypto`, runtime markers, and explicit warning that GODEBUG fips140 modes are test/audit only. No system certification claims.

- [x] **Step 2: Update tracker**

Add note in FP-06-09 rows referencing `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md` and this plan as first execution slice.

- [x] **Step 3: Verify markdown formatting**

Run: `git diff --check`
Expected: no whitespace/errors.

- [x] **Step 4: Commit**

```bash
git add docs/development/fips-build.md engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "docs: document FIPS runtime markers and align tracker"
```