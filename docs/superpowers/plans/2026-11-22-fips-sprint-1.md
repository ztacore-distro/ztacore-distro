# FIPS Sprint 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Close FP-02 through FP-05 of the P0 tracker — ship reproducible FIPS 140-3 builds for the three operators and `ztactl`, a verification gate, a crypto-primitives audit, and a CI matrix that produces standard and FIPS artifacts side by side.

**Architecture:** Use Go's native FIPS 140-3 mode (`GOFIPS140=v1.26.0`) at build time instead of the deprecated `GOEXPERIMENT=boringcrypto` mechanism the tracker was written against. Build both variants from the same sources via a `BIN_DIR` parameter in the Makefile, verify the linked module through `go version -m` and `crypto/fips140`, and add a separate CI job so standard and FIPS artifacts never share a name.

**Tech Stack:** Go 1.26.12+, `crypto/fips140`, GNU Make, Bash, GitHub Actions.

**Spec:** `engineering/P0_SPRINT_TRACKER.xlsx.md` (FP-01–FP-05) and `engineering/SPRINT_PLANS_P0.md` (P0 Gap 2, Sprint 1 tasks FIPS-1.1–1.5).

## Global Constraints

- Toolchain floor: Go **1.26.12** — Go Cryptographic Module v1.26.0 (CMVP cert #5581) is only complete from that release; earlier 1.26.x links an earlier iteration.
- FIPS module version pinned verbatim to `v1.26.0`; no `latest`, `inprocess`, or `certified` aliases.
- `GOFIPS140` is a **build-time** setting. Do not add `GODEBUG=fips140=on` to production images; it is only for audit testing.
- `GODEBUG=fips140=only` is a **test-only** mode (crashes by design) and must never reach a shipped image.
- The legacy `-tags=boringcrypto` / `GOEXPERIMENT=boringcrypto` path is unsupported and incompatible with native mode; do not introduce it.
- Standard builds must remain standard: no FIPS build settings in `bin/manager`, `bin/ztactl`, or their CI artifacts.
- All four Go modules are separate (`cli/ztactl` plus three under `operators/`); no root `go.mod` exists.

## Review Focus

- **Older toolchain silently links an earlier module iteration** — `verify-fips.sh` must assert `go version` >= 1.26.12 before any build; test: run script with a artificially low `GO_VERSION` check value and confirm it fails.
- **Non-FIPS algorithms (md5/sha1/rc4/des) panic under `fips140=only`** — audit script must find zero occurrences in production Go code; test: `GODEBUG=fips140=only go test ./...` in the evidence-collector module after the md5→sha256 change.
- **Standard binary accidentally linked with the FIPS module** — `verify-fips.sh` must assert `go version -m bin/ztactl` does *not* contain `GOFIPS140`; test: negative-control step in Task 3.
- **CI FIPS artifacts overwriting standard artifacts** — artifact names and image tags must differ; test: YAML assertion in Task 5 that both names are present and distinct.
- **`Enabled()` true but wrong module version** — verification must assert the exact `v1.26.0` string, not just a boolean; test: probe assertion in Task 3.

---

### Task 1: Go toolchain floor bump

**Files:**
- Modify: `go.mod` (×4): `cli/ztactl/go.mod`, `operators/classification-labeler/go.mod`, `operators/policy-evidence-collector/go.mod`, `operators/spire-trust-bundle-sync/go.mod`
- Modify: `.golangci.yml:4`, `Makefile:13`
- Modify: `.github/workflows/ci.yaml:19`, `.github/workflows/compliance.yaml:34`, `.github/workflows/ironbank.yaml:20`, `.github/workflows/release.yaml:20`

**Interfaces:**
- Consumes: nothing.
- Produces: `GO_VERSION = 1.26.12` available as a Make variable and as `${{ env.GO_VERSION }}` in every workflow.

- [ ] **Step 1: Replace every active `1.26.0` pin with `1.26.12`** in the nine files listed above. Leave `.golangci.bck.yml` untouched (inactive backup).
- [ ] **Step 2: Verify no active pin remains**

Run: `grep -rn "1\.26\.0" --include='go.mod' --include='*.yaml' --include='*.yml' Makefile .golangci.yml .github/ cli/ operators/`
Expected: no matches.

- [ ] **Step 3: Verify all modules still build**

Run: `make build`
Expected: exit 0; four binaries produced (`operators/*/bin/manager`, `bin/ztactl`).

- [ ] **Step 4: Commit**

```bash
git add go.mod cli/ztactl/go.mod operators/*/go.mod .golangci.yml Makefile .github/workflows/{ci,compliance,ironbank,release}.yaml
git commit -m "build: bump Go to 1.26.12 for validated FIPS module"
```

### Task 2: FIPS build targets (FP-02)

**Files:**
- Modify: `Makefile` (add `FIPS_MODULE_VERSION`, `BIN_DIR`; parameterize `build-operators`, `build-cli`; add `build-fips`)

**Interfaces:**
- Consumes: `GO_VERSION = 1.26.12` from Task 1.
- Produces: `make build-fips` → `operators/*/bin/fips/manager` and `bin/fips/ztactl`, each linked with `GOFIPS140=v1.26.0`; `make build` output path unchanged.

- [ ] **Step 1: Add `FIPS_MODULE_VERSION := v1.26.0` and `BIN_DIR ?= bin` near the other variables.**
- [ ] **Step 2: Parameterize the two build recipes** so operator binaries land at `$(BIN_DIR)/manager` (relative to each module) and the CLI at `$(ROOT_DIR)/$(BIN_DIR)/ztactl`.
- [ ] **Step 3: Add target**

```make
.PHONY: build-fips
build-fips: BIN_DIR = bin/fips
build-fips: export GOFIPS140 = $(FIPS_MODULE_VERSION)
build-fips: build-operators build-cli ## Build FIPS 140-3 variants of all binaries
```

- [ ] **Step 4: Build both variants and compare build settings**

Run: `make build && make build-fips && go version -m bin/ztactl | grep -c GOFIPS140; go version -m bin/fips/ztactl | grep GOFIPS140`
Expected: `0` then `build  GOFIPS140=v1.26.0`.

- [ ] **Step 5: Commit**

```bash
git add Makefile
git commit -m "build: add FIPS 140-3 build target"
```

### Task 3: FIPS verification script (FP-03)

**Files:**
- Create: `scripts/fips-probe/main.go`
- Create: `scripts/verify-fips.sh`
- Modify: `Makefile` (add `verify-fips` target, include it in `verify`)

**Interfaces:**
- Consumes: `FIPS_MODULE_VERSION` from Task 2; binaries from `make build-fips`.
- Produces: `scripts/verify-fips.sh` exits nonzero on any failed assertion; `make verify-fips` wraps it.

- [ ] **Step 1: Add probe with exact output**

`scripts/fips-probe/main.go` prints exactly `enabled=%t version=%s` using `fips140.Enabled()` and `fips140.Version()`; stdlib only, no `go.mod` needed.

- [ ] **Step 2: Write `scripts/verify-fips.sh`** with `set -euo pipefail` and these assertions, in order:
  1. `go version` reports a version >= 1.26.12 (fail with an explicit message otherwise).
  2. `GOFIPS140="$FIPS_MODULE_VERSION" go build -o "$tmp/probe" scripts/fips-probe/main.go` succeeds.
  3. `go version -m "$tmp/probe"` contains `GOFIPS140=$FIPS_MODULE_VERSION`.
  4. Running the probe prints `enabled=true version=$FIPS_MODULE_VERSION`.
  5. Each of `bin/fips/ztactl` and `operators/*/bin/fips/manager` exists and contains `GOFIPS140=$FIPS_MODULE_VERSION` in its build settings.
  6. Negative control: `bin/ztactl` exists and does **not** contain `GOFIPS140` in its build settings.

- [ ] **Step 3: Verify the gate fails when it should**

Run: `make build && rm -rf bin/fips operators/*/bin/fips && scripts/verify-fips.sh; echo "exit=$?"`
Expected: nonzero on assertion 5 (FIPS binaries absent) and the message names the missing binary.

- [ ] **Step 4: Make the target self-contained and verify it passes**

Declare `verify-fips: build-fips` so the target builds what it checks (needed because `make verify` must be self-contained). Run: `make verify-fips`
Expected: exit 0, all six assertions pass.

- [ ] **Step 5: Wire into `make verify`** by adding `verify-fips` to the `verify` target's prerequisites.

- [ ] **Step 6: Commit**

```bash
git add scripts/fips-probe/main.go scripts/verify-fips.sh Makefile
git commit -m "feat: add FIPS 140-3 build verification gate"
```

### Task 4: Crypto-primitives audit (FP-05)

**Files:**
- Modify: `operators/policy-evidence-collector/internal/oscal/generator.go:18,128-135`
- Create: `scripts/audit-crypto.sh`
- Modify: `Makefile` (add `audit-crypto`, include it in `verify`)

**Interfaces:**
- Consumes: nothing from earlier tasks.
- Produces: `newUUID(seed string) string` keeps its signature; output remains a deterministic RFC 4122 v4 UUID but derives from SHA-256 instead of MD5. `scripts/audit-crypto.sh` exits nonzero if any weak algorithm appears in production Go code.

- [ ] **Step 1: Add a unit test asserting `newUUID("same-seed")` is deterministic, differs for different seeds, and has v4/variant bits set.**

File: `operators/policy-evidence-collector/internal/oscal/generator_test.go` (extend existing file if present). Run `go test ./internal/oscal/ -run TestNewUUID` and confirm PASS with MD5 still in place (this is a characterization test, not a failing test).

- [ ] **Step 2: Replace MD5 with SHA-256 in `newUUID`**

Import `crypto/sha256`; compute `sum := sha256.Sum256([]byte(seed))`; copy `sum[:16]` into `b`. Update the doc comment to say SHA-256. Keep the v4/variant bit mask unchanged.

- [ ] **Step 3: Confirm no golden UUIDs depend on the old hash**

Run: `grep -rn "uuid" operators/policy-evidence-collector/ --include='*.json' --include='*.golden' --include='*_test.go'`
Expected: no hardcoded UUID values; only the non-nil assertion in `generator_test.go`.

- [ ] **Step 4: Run the audit under FIPS-only mode**

Run: `cd operators/policy-evidence-collector && GODEBUG=fips140=only go test ./... -count=1`
Expected: exit 0 with no panic from non-FIPS algorithms.

- [ ] **Step 5: Add `scripts/audit-crypto.sh`** — grep production `*.go` under `operators/` and `cli/` for imports of `crypto/md5`, `crypto/sha1`, `crypto/rc4`, `crypto/des`; print each hit with file and line; exit 1 if any found.

- [ ] **Step 6: Wire into `make verify` and run it**

Run: `make audit-crypto && make verify`
Expected: audit exits 0; full verify still exits 0.

- [ ] **Step 7: Commit**

```bash
git add operators/policy-evidence-collector/internal/oscal/generator.go operators/policy-evidence-collector/internal/oscal/generator_test.go scripts/audit-crypto.sh Makefile
git commit -m "fix: replace md5 with sha256 and add crypto audit gate"
```

### Task 5: CI standard + FIPS build matrix (FP-04)

**Files:**
- Modify: `.github/workflows/ci.yaml` (add `build-fips` job after `build`)
- Modify: four builder stages (`cli/ztactl/Dockerfile` and `operators/*/Dockerfile`) with `ARG GOFIPS140=off` / `ENV GOFIPS140=${GOFIPS140}` so standard builds stay standard and `docker build --build-arg GOFIPS140=v1.26.0` produces a FIPS image

**Interfaces:**
- Consumes: `make build-fips`, `make verify-fips`, `make audit-crypto` from Tasks 2–4; `GO_VERSION` from Task 1.
- Produces: a `build-fips` job uploading artifact `fips-artifacts`; image tag `:fips` in addition to the existing `:latest`.

- [ ] **Step 1: Add a `build-fips` job** with `name: Build (FIPS 140-3)`, `runs-on: ubuntu-latest`, `needs: [lint, unit-test]`, and `env.GOFIPS140: v1.26.0`. Steps: checkout, `actions/setup-go@v5` with `${{ env.GO_VERSION }}`, `make build-fips`, `make verify-fips`, `make audit-crypto`, `actions/upload-artifact@v4` with `name: fips-artifacts` and paths `bin/fips/`, `operators/*/bin/fips/`.
- [ ] **Step 2: Add FIPS-tagged images to the same job.** In the `build-fips` job loop over `operators/*/` and `cli/ztactl`, run `docker buildx build --load --build-arg GOFIPS140=v1.26.0 -t ${{ env.GHCR_REGISTRY }}/${{ env.PROJECT_NAME }}/$name:fips $dir`. The four Dockerfiles default `GOFIPS140=off`, so the existing `build` job's untagged-arg builds remain standard.
- [ ] **Step 3: Validate the workflow**

Run: `actionlint -no-color .github/workflows/ci.yaml`
Expected: exit 0 for the new job (pre-existing shellcheck warnings elsewhere in the file may remain; none from the new job).

- [ ] **Step 4: Assert artifact and tag separation**

Run: `python3 - <<'PY'
import yaml
d = yaml.safe_load(open('.github/workflows/ci.yaml'))
jobs = d['jobs']
assert 'build' in jobs and 'build-fips' in jobs
assert 'build-artifacts' in str(jobs['build'])
assert 'fips-artifacts' in str(jobs['build-fips'])
assert ':fips' in str(jobs['build-fips'])
print('CI FIPS separation OK')
PY`
Expected: `CI FIPS separation OK`.

- [ ] **Step 5: Commit**

```bash
git add .github/workflows/ci.yaml cli/ztactl/Dockerfile operators/*/Dockerfile
git commit -m "ci: add FIPS 140-3 build matrix alongside standard builds"
```
