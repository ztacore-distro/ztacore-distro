# FIPS Sprint 3 — Image Bases and Upstream Crypto Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Close tracker FP-11–FP-15 with honest, testable evidence: digest-pinned UBI 9 bases and opt-in distroless variants for owned Go images, provenance-gated upstream crypto observations, and a Cedar evaluator sidecar built with `aws-lc-rs` FIPS.

**Architecture:** Keep the Go build path unchanged (`GOFIPS140=v1.26.0`, standard path still default). Add small static-check scripts that emit the existing evidence JSON shape (`checks` with `id/component/level/expected/observed/status`, `summary`, verbatim `disclaimer`), merge their reports into `fips-evidence.json` through the existing repeatable `--runtime-report` flag, and add an additive Rust sidecar crate for Cedar policy evaluation. Upstream components stay `unknown`/`not_observed` unless a real attestation record exists; no upstream component is ever labelled FIPS-compliant by this repo.

**Tech Stack:** Bash, Python 3 (`unittest`), Go 1.26.12 floor, Rust 1.100 / Cargo (`cedar-policy` 4.15.0, `aws-lc-rs` 1.19.0 `fips`), Docker Buildx, Helm values, GitHub Actions.

**Spec:** `engineering/P0_SPRINT_TRACKER.xlsx.md` (FP-11–FP-15, lines 73–77) and `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md` (L0–L3 claim model and upstream-provenance rule).

## Global Constraints

- Native Go FIPS only: `GOFIPS140=v1.26.0`, Go toolchain floor `1.26.12`; no `GOEXPERIMENT=boringcrypto`, no `-tags=boringcrypto`, and no shipped `GODEBUG=fips140=on` or `GODEBUG=fips140=only` in Go images/manifests/CI.
- Rust is the only place a non-Go FIPS crypto module is used: `aws-lc-rs` 1.19.0 with Cargo feature `fips`; its FIPS build was verified locally on 2026-11-27 (release build, `aws-lc-fips-sys` 0.14.4) and takes about two minutes from a clean target directory.
- Status vocabulary is exactly `pass|fail|unknown|not_observed|not_applicable`. Never upgrade `unknown` or `not_observed` to `pass`. Static facts may be `pass`/`fail`; capability claims without vetted provenance are `unknown` or `not_observed`.
- Every generated report includes this verbatim disclaimer: `This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.`
- Upstream components (SPIRE, Cilium, Gatekeeper, Cedar) are never marked FIPS-compliant without vetted image provenance/vendor attestation. Absent attestation means `unknown`, not `pass`.
- The standard (non-FIPS) build and default Helm values stay unchanged; all FIPS artifacts are opt-in via build args, `--build-arg`, or `-f` overlays.
- `registry.access.redhat.com/ubi9/fips` and `gcr.io/distroless/static-fips` do not exist (registry checks on 2026-11-27: HTTP 404 and no such published image). FP-11 therefore means digest-pinned `registry.access.redhat.com/ubi9/ubi-micro` plus the linked Go module; FP-15 means published distroless-minimal variants with no system-FIPS claim.
- In-repo Cilium BoringSSL and Gatekeeper `boringcrypto` rebuilds are impossible (upstream Helm dependencies, no vendored source) and forbidden for Go. FP-12/FP-13 are delivered as config facts plus provenance gating, never as a compliance claim.

## Review Focus

- **Absent vendor attestation must not become `pass`.** Task 3 tests `upstream.<name>.provenance == unknown` with the default empty registry, and `upstream.<name>.fips-capability == unknown` even after a complete provenance record is supplied.
- **Default path must remain standard.** `scripts/test-values-fips.sh` (already in `make test-fips-scripts`) keeps `helm template` defaults free of `:fips` images; Task 2 tests that only `Dockerfile.distroless` files use the distroless base, never the four default Dockerfiles.
- **Forbidden Go crypto settings must stay out of executable files.** Task 1 test `test_no_forbidden_crypto_settings_in_executable_files` scans `Makefile`, `.github/workflows/ci.yaml`, `Dockerfile*`, and `scripts/*` for `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, and `GODEBUG=fips140=(on|only)`.
- **Every runtime base must be immutable.** Task 1 tests reject an unpinned or non-UBI 9 runtime `FROM`; Task 2 tests reject a distroless base without the pinned sha256 digest.
- **The Cedar sidecar must actually evaluate the repo's policies with the FIPS backend.** Task 4 tests an allow and a deny decision against `policies/cedar/policies/01-workload-read-own-namespace.cedar` and asserts `cryptoBackend == "aws-lc-rs"` with `cargoFeature == "fips"`.

---

### Task 1: UBI 9 base-image guard (FP-11)

**Files:**
- Modify: `cli/ztactl/Dockerfile`, `operators/classification-labeler/Dockerfile`, `operators/policy-evidence-collector/Dockerfile`, `operators/spire-trust-bundle-sync/Dockerfile`
- Create: `scripts/fips-image-base-check.sh`, `scripts/test-fips-image-base-check.sh`
- Modify: `Makefile` (`test-fips-scripts`, line 111)

**Interfaces:**
- Consumes: existing runtime `FROM registry.access.redhat.com/ubi9/ubi-micro:latest@sha256:dbd325b96bcd432dd42816d31412bdf1dc0fb973b79ed310344bc23c76c068db` in all four Dockerfiles; `ARG GOFIPS140=off` in each builder stage.
- Produces: `bash scripts/fips-image-base-check.sh --root <dir> --output <file>` → JSON `{"schemaVersion":1,"disclaimer":<verbatim string>,"checks":[{"id","component","level":"L1","expected","observed","status"}],"summary":{"pass":N,"fail":N,"unknown":0,"not_observed":0,"not_applicable":0}}`. Check IDs are `<component>.base.registry`, `<component>.base.digest`, `<component>.build.crypto-args`; components are `ztactl`, `classification-labeler`, `policy-evidence-collector`, `spire-trust-bundle-sync`.
- Produces: test runner `bash scripts/test-fips-image-base-check.sh` that uses `--root` fixtures and exits non-zero on any failed assertion.

- [ ] **Step 1: Write the failing shell test**

Create `scripts/test-fips-image-base-check.sh` with `set -euo pipefail`, `ROOT_DIR` derived from `BASH_SOURCE` like `scripts/test-values-fips.sh`, and these test functions (call each at the end; print `fips-image-base-check test: PASS` only if all pass):

```bash
assert_eq() { [[ "$2" == "$3" ]] || { echo "FAIL: $1: expected '$3', got '$2'" >&2; exit 1; }; }

test_real_dockerfiles_pass() {
  local out="$tmpdir/real.json"
  bash "$ROOT_DIR/scripts/fips-image-base-check.sh" --root "$ROOT_DIR" --output "$out"
  local n; n=$(python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); print(len([c for c in d["checks"] if c["status"]=="pass"]))' "$out")
  assert_eq "all checks pass" "$n" "12"
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert d["disclaimer"]=="This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."' "$out"
}

test_non_ubi_base_fails() {
  mkdir -p "$tmpdir/bad1"; cat > "$tmpdir/bad1/Dockerfile" <<'EOF'
FROM golang:1.26-alpine AS builder
ARG GOFIPS140=off
FROM alpine:3.20@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
EOF
  bash "$ROOT_DIR/scripts/fips-image-base-check.sh" --root "$tmpdir/bad1" --output "$tmpdir/bad1.json" && return 1
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert any(c["id"].endswith(".base.registry") and c["status"]=="fail" for c in d["checks"])' "$tmpdir/bad1.json"
}

test_unpinned_base_fails() {
  mkdir -p "$tmpdir/bad2"; cat > "$tmpdir/bad2/Dockerfile" <<'EOF'
FROM golang:1.26-alpine AS builder
ARG GOFIPS140=off
FROM registry.access.redhat.com/ubi9/ubi-micro:latest
EOF
  bash "$ROOT_DIR/scripts/fips-image-base-check.sh" --root "$tmpdir/bad2" --output "$tmpdir/bad2.json" && return 1
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert any(c["id"].endswith(".base.digest") and c["status"]=="fail" for c in d["checks"])' "$tmpdir/bad2.json"
}

test_forbidden_settings_fail() {
  mkdir -p "$tmpdir/bad3"; cat > "$tmpdir/bad3/Dockerfile" <<'EOF'
FROM golang:1.26-alpine AS builder
ARG GOFIPS140=off
ENV GOEXPERIMENT=boringcrypto
FROM registry.access.redhat.com/ubi9/ubi-micro:latest@sha256:dbd325b96bcd432dd42816d31412bdf1dc0fb973b79ed310344bc23c76c068db
EOF
  bash "$ROOT_DIR/scripts/fips-image-base-check.sh" --root "$tmpdir/bad3" --output "$tmpdir/bad3.json" && return 1
  python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert any(c["id"].endswith(".build.crypto-args") and c["status"]=="fail" for c in d["checks"])' "$tmpdir/bad3.json"
}

test_no_forbidden_crypto_settings_in_executable_files() {
  ! git -C "$ROOT_DIR" grep -n -E 'GOEXPERIMENT=boringcrypto|-tags=boringcrypto|GODEBUG=fips140=(on|only)' -- Makefile .github/workflows/ci.yaml ':(glob)**/Dockerfile*' scripts
}
```

Use a `tmpdir=$(mktemp -d)` with a `trap 'rm -rf "$tmpdir"' EXIT`, and make `test_real_dockerfiles_pass` tolerant of the four known paths only (fixture roots intentionally contain just one Dockerfile).

- [ ] **Step 2: Run the test to verify it fails**

Run: `bash scripts/test-fips-image-base-check.sh`
Expected: FAIL with “No such file or directory” for `scripts/fips-image-base-check.sh`.

- [ ] **Step 3: Implement `scripts/fips-image-base-check.sh`**

Write a bash script with `set -euo pipefail`, `ROOT_DIR` from `BASH_SOURCE`, flags `--root` (default `ROOT_DIR`) and `--output` (required), and a fixed `DISCLAIMER` constant holding the verbatim string from Global Constraints. For each of the four `(component, relative Dockerfile path)` pairs, read the file, take the **last** `FROM` line as the runtime base, and emit exactly three checks:

- `.base.registry` — `expected: registry.access.redhat.com/ubi9/<image>`; `status: pass` iff the runtime ref starts with `registry.access.redhat.com/ubi9/`, else `fail`.
- `.base.digest` — `expected: @sha256:<64 lowercase hex>`; `status: pass` iff the runtime ref ends with `@sha256:[0-9a-f]{64}`, else `fail`.
- `.build.crypto-args` — `expected: ARG GOFIPS140=<default>; no forbidden Go crypto settings`; `status: pass` iff the file contains `ARG GOFIPS140=` and contains none of `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, `GODEBUG=fips140=`, else `fail`.

`observed` is the matched runtime ref or the offending forbidden token. Missing Dockerfile → `fail` check (never skip). Write JSON with Python 3 from a heredoc, compute `summary` from the five allowed statuses, create the output parent directory, and exit non-zero if any check is `fail`.

- [ ] **Step 4: Add the policy comment to the four Dockerfiles**

In each of the four Dockerfiles, insert immediately above the existing runtime `FROM` line:

```dockerfile
# FIPS 140-3: crypto comes from the Go module linked at build time; base is UBI 9, pinned by digest.
```

Do not change the existing digest, builder stage, `ARG GOFIPS140=off`, or `ENTRYPOINT`.

- [ ] **Step 5: Run the test and the scripted FIPS suite**

Run: `bash scripts/test-fips-image-base-check.sh && make test-fips-scripts`
Expected: both PASS; the script writes `dist/fips-image-base-check.json` when invoked with `--output dist/fips-image-base-check.json`.

- [ ] **Step 6: Commit**

```bash
git add cli/ztactl/Dockerfile operators/*/Dockerfile scripts/fips-image-base-check.sh scripts/test-fips-image-base-check.sh Makefile
git commit -m "feat(fips): guard UBI 9 digest-pinned bases for owned images"
```

### Task 2: Opt-in distroless-minimal variants (FP-15)

**Files:**
- Create: `cli/ztactl/Dockerfile.distroless`, `operators/classification-labeler/Dockerfile.distroless`, `operators/policy-evidence-collector/Dockerfile.distroless`, `operators/spire-trust-bundle-sync/Dockerfile.distroless`
- Create: `scripts/fips-distroless-check.sh`, `scripts/test-fips-distroless-check.sh`
- Modify: `Makefile` (`build-fips-distroless`, `test-fips-scripts`)

**Interfaces:**
- Consumes: the four existing builder stages (`go build` with `CGO_ENABLED=0`, `ARG GOFIPS140=off`) and the pinned distroless index digest `sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5` for `gcr.io/distroless/static-debian13:nonroot`.
- Produces: `bash scripts/fips-distroless-check.sh --root <dir> --output <file>` → same JSON shape as Task 1, checks `<component>.distroless.base`, `<component>.distroless.crypto-args`, `<component>.distroless.no-system-fips-claim`, components named `<component>-distroless`.
- Produces: `make build-fips-distroless` → four images tagged `ghcr.io/ztacore-distro/<component>:fips-distroless`, each built with `--build-arg GOFIPS140=v1.26.0` and `-f Dockerfile.distroless`.

- [ ] **Step 1: Write the failing test**

Create `scripts/test-fips-distroless-check.sh` following the Task 1 test pattern with assertions:

```bash
bash "$ROOT_DIR/scripts/fips-distroless-check.sh" --root "$ROOT_DIR" --output "$out"
python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert len(d["checks"])==12 and all(c["status"]=="pass" for c in d["checks"])' "$out"
python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); assert d["disclaimer"]=="This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."' "$out"
```

Add fixture cases that assert `fail` for (a) a `Dockerfile.distroless` whose runtime `FROM` lacks `@sha256:`, (b) one using the default UBI micro base, and (c) one containing `ENV GODEBUG=fips140=on`. Add an assertion that none of the four default `Dockerfile` files contains `gcr.io/distroless/`.

- [ ] **Step 2: Run the test to verify it fails**

Run: `bash scripts/test-fips-distroless-check.sh`
Expected: FAIL because `scripts/fips-distroless-check.sh` and the four `Dockerfile.distroless` files do not exist.

- [ ] **Step 3: Create the four distroless Dockerfiles**

Each file mirrors its sibling `Dockerfile` builder stage verbatim (same base `golang:1.26-alpine`, `ARG GOFIPS140=off`, module copy, `CGO_ENABLED=0 go build -ldflags="-s -w" -o <binary> ./cmd/<entry>`) and ends with:

```dockerfile
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

# Native Go FIPS module is linked at build time; this base makes no system-FIPS claim.
COPY --from=builder /workspace/<binary> /<binary>
USER 65532:65532
ENTRYPOINT ["/<binary>"]
```

`<binary>` is `ztactl` for the CLI and `manager` for the three operators; entrypoints are `./cmd/ztactl` for the CLI and `./cmd/manager` for operators. Keep the `#checkov:skip=CKV_DOCKER_2` comment on the CLI variant. Do not add `GODEBUG`, `GOEXPERIMENT`, or a shell.

- [ ] **Step 4: Implement `scripts/fips-distroless-check.sh`**

Same structure and JSON shape as Task 1's script, with these check semantics:

- `.distroless.base` — `pass` iff the last `FROM` ref equals `gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5`; else `fail`.
- `.distroless.crypto-args` — `pass` iff the file contains `ARG GOFIPS140=` and none of the forbidden tokens from Global Constraints; else `fail`.
- `.distroless.no-system-fips-claim` — `pass` iff the file contains the literal comment `this base makes no system-FIPS claim`; else `fail`.

Missing file → `fail` checks. Exit non-zero on any `fail`.

- [ ] **Step 5: Wire the Makefile and verify**

Add to `Makefile` above `build-chart`:

```make
.PHONY: build-fips-distroless
build-fips-distroless: ## Build opt-in distroless-minimal FIPS-linked images
	@for dir in $(OPERATORS_DIR)/*/; do \
		if [ -f "$$dir/Dockerfile.distroless" ]; then \
			name=$$(basename $$dir); \
			docker buildx build --load --build-arg GOFIPS140=v1.26.0 -f "$$dir/Dockerfile.distroless" -t "$(GHCR_REGISTRY)/$(PROJECT_NAME)/$$name:fips-distroless" "$$dir"; \
		fi; \
	done
	@docker buildx build --load --build-arg GOFIPS140=v1.26.0 -f "$(CLI_DIR)/Dockerfile.distroless" -t "$(GHCR_REGISTRY)/$(PROJECT_NAME)/ztactl:fips-distroless" "$(CLI_DIR)"
```

Define `GHCR_REGISTRY ?= ghcr.io` and `PROJECT_NAME ?= ztacore-distro` near the Makefile version variables, and add `@bash scripts/test-fips-distroless-check.sh` to `test-fips-scripts`.

Run: `bash scripts/test-fips-distroless-check.sh && make test-fips-scripts && git diff --check`
Expected: all PASS; no Docker daemon required by the tests.

- [ ] **Step 6: Commit**

```bash
git add 'Dockerfile*' scripts/fips-distroless-check.sh scripts/test-fips-distroless-check.sh Makefile
git commit -m "feat(fips): add opt-in distroless-minimal image variants"
```

### Task 3: Upstream config facts and provenance gating (FP-12, FP-13)

**Files:**
- Create: `config/fips-upstream-provenance.json`
- Modify: `scripts/fips-image-inventory.py`, `scripts/test-fips-image-inventory.py`
- Modify: `scripts/fips-evidence-report.py`, `scripts/test-fips-evidence-report.py`
- Modify: `Makefile` (`fips-image-inventory`, `fips-evidence-report`)

**Interfaces:**
- Consumes: `charts/ztacore/values.yaml` for `cilium.encryption` facts; `charts/ztacore/values-fips.yaml` for image refs and SPIRE config; the new provenance registry.
- Produces: inventory entries for all five upstream components (`spire-server`, `spire-agent`, `gatekeeper`, `cilium`, `cedar`) with optional `config` and `provenance` objects, even when no image ref is configured.
- Produces: evidence checks `<name>.provenance`, `<name>.fips-capability`, and `cilium.config.encryption`, with levels `L1` and statuses from the vocabulary in Global Constraints.

- [ ] **Step 1: Write failing inventory tests**

Add to `scripts/test-fips-image-inventory.py`:

```python
def test_cilium_encryption_facts_are_emitted(self):
    # values fixture: "cilium:\n  encryption:\n    enabled: true\n    type: \"wireguard\"\n    nodeEncryption: true\n"
    # run with --config-values, assert inventory cilium entry config ==
    # {"encryption": {"enabled": True, "type": "wireguard", "nodeEncryption": True}}

def test_all_upstream_components_are_always_emitted(self):
    # minimal values fixture with no upstream image refs
    # assert {"spire-server","spire-agent","gatekeeper","cilium","cedar"}
    # <= {i["component"] for i in images} and all have "provenance" dict

def test_provenance_is_copied_into_inventory(self):
    # provenance fixture with components.cilium.vendor = "Example Vendor"
    # assert cilium entry provenance["vendor"] == "Example Vendor"
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `python3 scripts/test-fips-image-inventory.py -v`
Expected: FAIL on the three new tests (`--config-values` / `--provenance` unrecognised).

- [ ] **Step 3: Implement inventory changes**

In `scripts/fips-image-inventory.py`:

- Add argparse flags `--config-values` (default `charts/ztacore/values.yaml`) and `--provenance` (default `config/fips-upstream-provenance.json`).
- Add `def config_facts(data: dict) -> dict` returning `{"encryption": {"enabled": ..., "type": ..., "nodeEncryption": ...}}` from `data["cilium"]["encryption"]` (missing keys → `None`), never raising; this object becomes the inventory entry's `config`.
- Load the provenance JSON with a `get("components", {})` default of `{}` when the file is missing or malformed; do not fail the whole inventory on bad provenance.
- Replace the `upstream` loop with a fixed list of `(component, image_path)` pairs for `spire-server`, `spire-agent`, `gatekeeper`, `cilium`, `cedar`. Always append an entry with `repository`, `tag`, `digest` (possibly `None`), `source`, `config` (spire config facts / cilium encryption facts / `None`), and `provenance` (the registry record or `{"vendor": None, "imageDigest": None, "attestationRef": None, "verification": "unverified"}`). Keep `source: "values-fips.yaml"`.

- [ ] **Step 4: Implement the default provenance registry**

Create `config/fips-upstream-provenance.json`:

```json
{
  "schemaVersion": 1,
  "disclaimer": "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.",
  "components": {
    "cilium": {"vendor": null, "imageDigest": null, "attestationRef": null, "verification": "unverified"},
    "gatekeeper": {"vendor": null, "imageDigest": null, "attestationRef": null, "verification": "unverified"},
    "spire-server": {"vendor": null, "imageDigest": null, "attestationRef": null, "verification": "unverified"},
    "spire-agent": {"vendor": null, "imageDigest": null, "attestationRef": null, "verification": "unverified"},
    "cedar": {"vendor": null, "imageDigest": null, "attestationRef": null, "verification": "unverified"}
  }
}
```

Add a comment in `docs/superpowers/plans`? No — document the file in Task 5. No `pass` may be derived from this file until a real vendor record is inserted by a human.

- [ ] **Step 5: Write failing evidence tests**

Add to `scripts/test-fips-evidence-report.py`:

```python
def test_upstream_provenance_is_unknown_when_absent(self):
    # inventory entry for spire-server with empty provenance record
    # assert check "spire-server.provenance".status == "unknown"
    # assert check "spire-server.fips-capability".status == "unknown"

def test_complete_provenance_does_not_upgrade_capability(self):
    # provenance with vendor="Vendor", imageDigest="sha256:"+64*"a",
    #   attestationRef="https://example.invalid/attestation", verification="vendor-attested"
    # assert "gatekeeper.provenance" == "pass"
    # assert "gatekeeper.fips-capability" == "unknown"
    # assert component gatekeeper status remains "unknown"

def test_cilium_encryption_config_checks(self):
    # wireguard enabled -> "cilium.config.encryption" pass
    # type "not-a-cipher" -> fail; missing config -> unknown

def test_rejected_provenance_fails(self):
    # verification="rejected" -> provenance check fail, component status fail
```

- [ ] **Step 6: Run the evidence tests to verify they fail**

Run: `python3 scripts/test-fips-evidence-report.py -v`
Expected: FAIL because the new checks do not exist.

- [ ] **Step 7: Implement evidence checks**

In `scripts/fips-evidence-report.py`, add `def upstream_checks(img: dict) -> list` and call it for every component whose inventory entry has `type == "upstream"` (or whose name is in the fixed upstream set) before the `runtime_report` merge loop. Emit exactly:

- `{"id": f"{name}.provenance", "component": name, "level": "L1", "expected": "vendor + sha256 image digest + attestation reference + verification=vendor-attested", "observed": provenance, "status": status}` where `status` is `pass` iff all four fields are non-empty and `verification == "vendor-attested"` and `imageDigest` matches `^sha256:[0-9a-f]{64}$`; `fail` iff `verification == "rejected"`; otherwise `unknown`.
- `{"id": f"{name}.fips-capability", "component": name, "level": "L1", "expected": "vetted vendor FIPS validation", "observed": <provenance or None>, "status": "unknown", "reason": "Upstream component: no in-repo FIPS validation; vendor attestation required."}`. This check is always `unknown` — never `pass` from configuration or provenance alone.
- For `cilium` only, read `encryption_facts = (img.get("config") or {}).get("encryption")` and emit `{"id": "cilium.config.encryption", "component": "cilium", "level": "L1", "expected": "enabled wireguard|ipsec with nodeEncryption", "observed": encryption_facts, "status": status}` where `pass` iff `enabled is True` and `type in ("wireguard","ipsec")` and `nodeEncryption is True`; `fail` iff `enabled is True` and `type` is a non-null unsupported value; `unknown` otherwise.

Apply `merge_status` to the component's status for any `fail` check. Do not change the existing owned-component L0/L1 checks, SPIRE key-type check, or `merge_runtime_report` behaviour. Keep the verbatim disclaimer.

- [ ] **Step 8: Wire the Makefile and verify**

In `Makefile`, change `fips-image-inventory` to add `--config-values charts/ztacore/values.yaml --provenance config/fips-upstream-provenance.json`, and `fips-evidence-report` to depend on `fips-image-inventory` as before (no new flags needed because inventory now carries the facts).

Run: `python3 scripts/test-fips-image-inventory.py && python3 scripts/test-fips-evidence-report.py && make test-fips-scripts && git diff --check`
Expected: all PASS; generated evidence still has the exact disclaimer and only the five allowed statuses.

- [ ] **Step 9: Commit**

```bash
git add config/fips-upstream-provenance.json scripts/fips-image-inventory.py scripts/test-fips-image-inventory.py scripts/fips-evidence-report.py scripts/test-fips-evidence-report.py Makefile
git commit -m "feat(fips): gate upstream crypto claims on vetted provenance"
```

### Task 4: Cedar evaluator sidecar with aws-lc-rs FIPS (FP-14)

**Files:**
- Create: `cedar-evaluator/Cargo.toml`, `cedar-evaluator/Cargo.lock`, `cedar-evaluator/src/lib.rs`, `cedar-evaluator/src/main.rs`, `cedar-evaluator/tests/policy_eval.rs`, `cedar-evaluator/Dockerfile`
- Create: `scripts/fips-cedar-report.sh`, `scripts/test-fips-cedar-report.sh`
- Modify: `Makefile` (`test-cedar-fips`, `build-cedar-fips`, `test-fips-scripts`)

**Interfaces:**
- Consumes: `policies/cedar/policies/01-workload-read-own-namespace.cedar` and pinned versions `cedar-policy = "=4.15.0"`, `aws-lc-rs = "=1.19.0"` (features `fips`, `alloc`, `ring-io`, `ring-sig-verify`; `default-features = false`), `serde_json = "1"`.
- Produces: `pub fn evaluate(policy_src: &str, entities_json: &str, request_json: &str) -> Result<String, String>` in `cedar-evaluator/src/lib.rs`, returning a JSON string with keys `decision` (`"allow"`/`"deny"`) and `reason` (string).
- Produces: `pub fn crypto_backend() -> &'static str` returning `"aws-lc-rs"` and `pub fn cargo_fips_feature() -> &'static str` returning `"fips"`.
- Produces: CLI `cedar-evaluator --policy <file> --entities <file> --request <file>` printing that JSON to stdout.
- Produces: `bash scripts/fips-cedar-report.sh --binary <path> --manifest <path> --output <file>` emitting the standard JSON shape with checks `cedar-evaluator.build.fips-feature`, `cedar-evaluator.build.binary-sha256`, `cedar-evaluator.fips-capability` (component `cedar-evaluator`, level `L1`).

- [ ] **Step 1: Write the failing Rust tests**

Create `cedar-evaluator/tests/policy_eval.rs`:

```rust
use cedar_evaluator::{cargo_fips_feature, crypto_backend, evaluate};

const POLICY: &str = include_str!("../../policies/cedar/policies/01-workload-read-own-namespace.cedar");

#[test]
fn allow_when_trust_domain_matches_and_classification_is_le() {
    let entities = r#"[{"uid":{"type":"Workload","id":"w1"},"attrs":{"trustDomain":"example.org","classification":1}},
                       {"uid":{"type":"Resource","id":"r1"},"attrs":{"trustDomain":"example.org","classification":2}},
                       {"uid":{"type":"Action","id":"Read"},"attrs":{}}]"#;
    let request = r#"{"principal":{"type":"Workload","id":"w1"},"action":{"type":"Action","id":"Read"},"resource":{"type":"Resource","id":"r1"},"context":{}}"#;
    let out: serde_json::Value = serde_json::from_str(&evaluate(POLICY, entities, request).unwrap()).unwrap();
    assert_eq!(out["decision"], "allow");
}

#[test]
fn deny_when_classification_exceeds_resource() {
    // same entities but workload classification 3, resource classification 2
    // assert out["decision"] == "deny"
}

#[test]
fn crypto_backend_is_aws_lc_fips() {
    assert_eq!(crypto_backend(), "aws-lc-rs");
    assert_eq!(cargo_fips_feature(), "fips");
}
```

Use the Cedar 4.15 JSON entity/request shapes shown above; adjust only the serde representation if the crate rejects it, keeping the assertions unchanged.

- [ ] **Step 2: Run the tests to verify they fail**

Run: `cargo test --manifest-path cedar-evaluator/Cargo.toml`
Expected: FAIL because the crate does not exist.

- [ ] **Step 3: Create the crate and implement the library and CLI**

Create `cedar-evaluator/Cargo.toml` with exactly:

```toml
[package]
name = "cedar-evaluator"
version = "0.1.0"
edition = "2021"

[dependencies]
cedar-policy = "=4.15.0"
aws-lc-rs = { version = "=1.19.0", default-features = false, features = ["fips", "alloc", "ring-io", "ring-sig-verify"] }
serde_json = "1"
```

Implement `evaluate` by parsing `policy_src` with `cedar_policy::PolicySet`, deserializing the two JSON strings into Cedar entities/request, calling the authorizer, and returning `{"decision": ..., "reason": ...}`; call `aws_lc_rs::digest::digest(&aws_lc_rs::digest::SHA256, decision.as_bytes())` once so the FIPS backend is on the evaluation path. Implement `main.rs` with a three-flag CLI that reads the files and prints the library result. Generate and commit `Cargo.lock`.

- [ ] **Step 4: Run the Rust tests to verify they pass**

Run: `cargo test --manifest-path cedar-evaluator/Cargo.toml`
Expected: all three tests PASS (first clean build takes roughly two minutes while `aws-lc-fips-sys` compiles).

- [ ] **Step 5: Write and implement the Cedar evidence check**

Create `scripts/test-fips-cedar-report.sh` with fixture assertions:

```bash
bash "$ROOT_DIR/scripts/fips-cedar-report.sh" --binary /bin/true --manifest "$ROOT_DIR/cedar-evaluator/Cargo.toml" --output "$out"
python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); c={x["id"]:x["status"] for x in d["checks"]}; assert c["cedar-evaluator.build.fips-feature"]=="pass" and c["cedar-evaluator.fips-capability"]=="unknown"' "$out"
```

Add a fixture manifest without `features = ["fips"]` and assert `.build.fips-feature == "fail"`. Implement `scripts/fips-cedar-report.sh` to compute the binary SHA256 with `sha256sum`, check the manifest for the literal `features = ["fips"]` on the `aws-lc-rs` line, always set `.fips-capability` to `unknown` with reason `No vendor attestation for the aws-lc-rs FIPS module; runtime capability not claimed.`, include the verbatim disclaimer, and exit non-zero only on `fail`.

- [ ] **Step 6: Add the sidecar Dockerfile and Makefile targets**

`cedar-evaluator/Dockerfile`: builder `FROM rust:1.100-bookworm AS builder`, install `cmake` in the builder, copy the crate, `RUN cargo build --release`, runtime `FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5`, copy the binary, `USER 65532:65532`, vector-form `ENTRYPOINT ["/cedar-evaluator"]`.

Add to `Makefile`:

```make
.PHONY: test-cedar-fips
test-cedar-fips: ## Run Cedar/aws-lc-rs FIPS evaluator tests
	@cargo test --manifest-path $(ROOT_DIR)/cedar-evaluator/Cargo.toml

.PHONY: build-cedar-fips
build-cedar-fips: ## Build the opt-in Cedar FIPS evaluator image
	@docker buildx build --load -f $(ROOT_DIR)/cedar-evaluator/Dockerfile -t "$(GHCR_REGISTRY)/$(PROJECT_NAME)/cedar-evaluator:fips" $(ROOT_DIR)/cedar-evaluator
```

Add `@bash scripts/test-fips-cedar-report.sh` and `@$(MAKE) test-cedar-fips` to `test-fips-scripts`.

Run: `make test-fips-scripts && git diff --check`
Expected: PASS; no Docker daemon needed.

- [ ] **Step 7: Commit**

```bash
git add cedar-evaluator scripts/fips-cedar-report.sh scripts/test-fips-cedar-report.sh Makefile
git commit -m "feat(fips): add Cedar evaluator with aws-lc-rs FIPS backend"
```

### Task 5: CI, docs, and tracker integration

**Files:**
- Modify: `.github/workflows/ci.yaml` (`build-fips`, lines 294–357)
- Modify: `docs/development/fips-build.md`, `docs/operations/fips-runtime-validation.md`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md` (FP-11–FP-15 rows, lines 73–77)

**Interfaces:**
- Consumes: `dist/fips-image-base-check.json`, `dist/fips-distroless-check.json`, `dist/fips-cedar-report.json` from Tasks 1/2/4; `dist/fips-image-inventory.json` from Task 3.
- Produces: `dist/fips-evidence.json` that merges the three support reports via the existing repeatable `--runtime-report` flag and carries all their checks verbatim; CI artifacts `fips-artifacts` including the three new JSON files and `cedar-evaluator` build output.

- [ ] **Step 1: Write a failing CI wiring test**

Add to `scripts/test-fips-image-base-check.sh` a function `test_ci_wires_all_fips_reports()` that asserts `.github/workflows/ci.yaml` contains each literal string:

```bash
for needle in \
  'fips-image-base-check.sh --root . --output dist/fips-image-base-check.json' \
  'fips-distroless-check.sh --root . --output dist/fips-distroless-check.json' \
  'fips-cedar-report.sh --binary dist/cedar-evaluator --manifest cedar-evaluator/Cargo.toml --output dist/fips-cedar-report.json' \
  '--runtime-report dist/fips-image-base-check.json' \
  '--runtime-report dist/fips-distroless-check.json' \
  '--runtime-report dist/fips-cedar-report.json' \
  '--config-values charts/ztacore/values.yaml --provenance config/fips-upstream-provenance.json'; do
  grep -qF "$needle" "$ROOT_DIR/.github/workflows/ci.yaml" || { echo "FAIL: CI missing: $needle" >&2; exit 1; }
done
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `bash scripts/test-fips-image-base-check.sh`
Expected: FAIL on the first missing CI string.

- [ ] **Step 3: Wire the CI job**

In the `build-fips` job of `.github/workflows/ci.yaml`, after “Test FIPS scripts” and before “Set up Docker Buildx”, add a step “Generate image-base and Cedar FIPS evidence” running the three report commands from Step 1 (using `dist/cedar-evaluator` as the binary path after `make test-cedar-fips` has produced a debug binary; copy `target/debug/cedar-evaluator` to `dist/cedar-evaluator` before generating the report). Change the “Generate FIPS image inventory” and “Generate FIPS evidence report” commands to the exact flag strings asserted in Step 1, appending all three `--runtime-report` flags to the evidence command. After the existing FIPS Docker image build, add a step “Build opt-in FIPS variants” running `make build-fips-distroless` and `make build-cedar-fips`. Extend `fips-artifacts` `path` with `dist/fips-image-base-check.json`, `dist/fips-distroless-check.json`, `dist/fips-cedar-report.json`, `dist/cedar-evaluator`.

- [ ] **Step 4: Update the docs**

In `docs/development/fips-build.md`, add a “Sprint 3 image and upstream evidence” section containing:

- the UBI 9 digest-pinned base rule and the fact that FIPS comes from the linked Go module, not the base image;
- `make build-fips-distroless` as opt-in, with the explicit sentence `The distroless variants make no system-FIPS claim; they are not `static-fips` images.`;
- the Cedar sidecar commands `make test-cedar-fips` and `make build-cedar-fips`, with `aws-lc-rs` `fips` and the fact that `cedar-evaluator.fips-capability` stays `unknown` without vendor attestation;
- the provenance registry path and the rule that editing it does not certify anything;
- the verbatim disclaimer.

In `docs/operations/fips-runtime-validation.md`, add the three new report commands to the evidence section and a paragraph stating that Cilium/Gatekeeper crypto builds are not performed in this repo and are recorded as config/provenance observations only.

- [ ] **Step 5: Update the tracker honestly**

In `engineering/P0_SPRINT_TRACKER.xlsx.md`, set:

- FP-11 Status `Complete`, Notes: `All four owned Dockerfiles use digest-pinned registry.access.redhat.com/ubi9/ubi-micro; fips-image-base-check.sh enforces it. Literal ubi9/fips image does not exist (registry 404).`
- FP-12 Status `Blocked`, Blocker `Vendor attestation`, Notes: `In-repo Cilium BoringSSL build not possible; WireGuard config fact + provenance gate implemented, FIPS capability remains unknown.`
- FP-13 Status `Blocked`, Blocker `Vendor attestation`, Notes: `Gatekeeper boringcrypto build forbidden for Go; provenance gate implemented, no compliance claim.`
- FP-14 Status `Complete`, Notes: `cedar-evaluator sidecar uses cedar-policy 4.15.0 + aws-lc-rs 1.19.0 fips; policy eval tests pass; runtime FIPS capability unknown pending attestation.`
- FP-15 Status `Complete`, Notes: `Opt-in distroless-minimal variants added; published static-fips image does not exist, so no system-FIPS claim is made.`

Do not change any other tracker row.

- [ ] **Step 6: Verify the whole branch**

Run:

```bash
bash scripts/test-fips-image-base-check.sh
make test-fips-scripts && make test-unit && git diff --check
python3 scripts/test-fips-image-inventory.py && python3 scripts/test-fips-evidence-report.py
make fips-build-report && make fips-image-inventory
bash scripts/fips-image-base-check.sh --root . --output dist/fips-image-base-check.json
bash scripts/fips-distroless-check.sh --root . --output dist/fips-distroless-check.json
bash scripts/fips-cedar-report.sh --binary cedar-evaluator/target/debug/cedar-evaluator --manifest cedar-evaluator/Cargo.toml --output dist/fips-cedar-report.json
python3 scripts/fips-evidence-report.py --build-report dist/fips-build-report.json --image-inventory dist/fips-image-inventory.json --output dist/fips-evidence.json --profile fips --chart-version 0.1.8-gtm --runtime-report dist/fips-image-base-check.json --runtime-report dist/fips-distroless-check.json --runtime-report dist/fips-cedar-report.json
python3 scripts/fips-evidence-to-oscal.py --input dist/fips-evidence.json --output dist/fips-evidence.oscal.json
```

Expected: all PASS; `dist/fips-evidence.json` contains the exact disclaimer, only allowed statuses, and checks from Tasks 1–4; `dist/fips-evidence.oscal.json` is valid JSON.

- [ ] **Step 7: Commit**

```bash
git add .github/workflows/ci.yaml docs/development/fips-build.md docs/operations/fips-runtime-validation.md engineering/P0_SPRINT_TRACKER.xlsx.md scripts/test-fips-image-base-check.sh
git commit -m "chore(fips): wire Sprint 3 evidence into CI and docs"
```
