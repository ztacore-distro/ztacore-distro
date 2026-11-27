# Host-Level FIPS Configuration Guidance Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add opt-in host FIPS configuration guidance (FP-16, FP-17) plus a read-only checker whose evidence never overclaims system FIPS.

**Architecture:** Two operations documents and one example OpenSSL config give customers host-side instructions; a Python checker reads nominated host files and emits evidence-shaped JSON with the project's status vocabulary. Nothing mutates a host and nothing changes the native Go build path.

**Tech Stack:** Python 3 standard library (`unittest`, `json`, `argparse`), Markdown docs, GNU Make.

**Spec:** `docs/superpowers/specs/2026-11-27-fips-host-config-design.md`

## Global Constraints

- Go floor `1.26.12`; FIPS module `GOFIPS140=v1.26.0`; no `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer in every report: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- No claim that ZTA Core images, binaries, or the complete system are system-FIPS validated; no shipped `fipsmodule.cnf`; no host-mutating automation.
- Standard, non-FIPS path and default chart values remain unchanged.

## Review Focus

- **Missing host files must not become `pass`** — test `test_missing_inputs_are_not_observed` in Task 1.
- **Partially configured host must not become `pass`** — test `test_partial_config_does_not_pass` in Task 1.
- **Shipped example config must be recognized as configured** — test `test_example_config_is_recognized` in Task 2.
- **Disclaimer and status vocabulary must be exact** — test `test_report_shape_and_vocabulary` in Task 1.
- **Docs must not assert system-FIPS for images/binaries** — test `test_docs_contain_no_system_fips_claim` in Task 2.

---

### Task 1: Read-only host configuration checker

**Files:**
- Create: `scripts/fips-host-config-check.py`
- Create: `scripts/test-fips-host-config-check.py`

**Interfaces:**
- Consumes: two caller-supplied file paths (GRUB config, OpenSSL config); missing files are observations, not errors.
- Produces: `python3 scripts/fips-host-config-check.py --grub <path> --openssl-config <path> --output <path>` → JSON `{"schemaVersion":1,"disclaimer":<verbatim string>,"checks":[{"id","level":"L1","expected","observed","status"}],"summary":{"pass":N,"fail":N,"unknown":0,"not_observed":N,"not_applicable":0}}` with IDs `host.kernel.fips-arg`, `host.openssl.provider-include`, `host.openssl.provider-activation`; exits 1 when any check is `fail`.
- Produces: test runner `python3 scripts/test-fips-host-config-check.py` with real temp-file fixtures.

- [ ] **Step 1: Write the failing tests**

Create `scripts/test-fips-host-config-check.py` with `unittest` and `tempfile.TemporaryDirectory`. Write these four tests, each invoking the checker as a subprocess with `--grub`, `--openssl-config`, `--output` and loading the emitted JSON:

  - `test_missing_inputs_are_not_observed`: pass two paths that do not exist; assert all three check statuses are `not_observed`, `summary.not_observed == 3`, and the process exits 0.
  - `test_partial_config_does_not_pass`: GRUB file contains `GRUB_CMDLINE_LINUX="quiet fips=1"`; OpenSSL file contains only `# no provider configuration`; assert `host.kernel.fips-arg == "pass"` and the two OpenSSL checks are `fail`, and the process exits 1.
  - `test_fully_configured_host_passes`: GRUB file as above; OpenSSL file contains `.include /etc/ssl/fipsmodule.cnf`, `providers = provider_sect`, and a `[provider_sect]` section with `fips = fips_sect`; assert all three statuses `pass`, `summary.pass == 3`, and exit 0.
  - `test_report_shape_and_vocabulary`: from the fully configured case, assert `schemaVersion == 1`, `disclaimer` equals the verbatim string, and every status is in `{"pass","fail","unknown","not_observed","not_applicable"}`.

Run: `python3 scripts/test-fips-host-config-check.py`
Expected: FAIL — script does not exist yet.

- [ ] **Step 2: Implement the checker**

Create `scripts/fips-host-config-check.py`: argparse with required `--grub`, `--openssl-config`, `--output`; read each file with `Path.read_text()` only when it exists. For `host.kernel.fips-arg`, pass when `fips=1` appears on a `GRUB_CMDLINE_LINUX` or `GRUB_CMDLINE_LINUX_DEFAULT` line; fail when the GRUB file exists without that token; `not_observed` when the file is missing. For `host.openssl.provider-include`, pass when a line begins with `.include` and references a `fipsmodule.cnf` path. For `host.openssl.provider-activation`, pass when `providers = provider_sect` appears and a `[provider_sect]` section contains `fips = fips_sect`. Missing OpenSSL file → `not_observed` for both OpenSSL checks. Emit the exact JSON shape above, create the output parent directory, and exit 1 iff any status is `fail`.

- [ ] **Step 3: Run the tests**

Run: `python3 scripts/test-fips-host-config-check.py`
Expected: PASS — 4 tests, 0 failures.

- [ ] **Step 4: Commit**

```bash
git add scripts/fips-host-config-check.py scripts/test-fips-host-config-check.py
git commit -m "feat(fips): add read-only host FIPS configuration checker"
```

---

### Task 2: Host configuration guidance and example config

**Files:**
- Create: `docs/operations/fips-host-configuration.md`
- Create: `docs/examples/fips/openssl.cnf.example`
- Modify: `scripts/test-fips-host-config-check.py`

**Interfaces:**
- Consumes: checker CLI and JSON shape from Task 1.
- Produces: `docs/examples/fips/openssl.cnf.example` as a valid input to `--openssl-config` that yields `pass` for both OpenSSL checks.
- Produces: `docs/operations/fips-host-configuration.md` with FP-16 and FP-17 instructions and the verbatim disclaimer.

- [ ] **Step 1: Add failing tests**

Append two tests to `scripts/test-fips-host-config-check.py`:

  - `test_example_config_is_recognized`: run the checker with `--openssl-config docs/examples/fips/openssl.cnf.example` and a nonexistent GRUB path; assert both OpenSSL checks are `pass` and `host.kernel.fips-arg == "not_observed"`.
  - `test_docs_contain_no_system_fips_claim`: read `docs/operations/fips-host-configuration.md`; assert the verbatim disclaimer is present, `fips=1` and `GRUB_CMDLINE_LINUX` are present, `fipsmodule.cnf` and `provider_sect` are present, and the phrases `system-FIPS certified`, `FIPS 140-3 certified system`, and `images are FIPS validated` are absent.

Run: `python3 scripts/test-fips-host-config-check.py`
Expected: FAIL on the two new tests (missing example file and missing doc).

- [ ] **Step 2: Write the example config**

Create `docs/examples/fips/openssl.cnf.example` containing `.include /etc/ssl/fipsmodule.cnf`, `openssl_conf = openssl_init`, `[openssl_init] providers = provider_sect`, `[provider_sect] fips = fips_sect`, and a `[fips_sect]` header with a comment that `fipsmodule.cnf` must be generated on the host with `openssl fipsinstall`. Do not ship a `fipsmodule.cnf`.

- [ ] **Step 3: Write the guidance document**

Create `docs/operations/fips-host-configuration.md`: explain that these steps are opt-in customer-host configuration for kernels/OpenSSL and are not a claim about ZTA Core images or Go binaries; show GRUB `fips=1` setup via `GRUB_CMDLINE_LINUX` with a reboot and verification step; show OpenSSL FIPS provider setup using the example config and host-generated `fipsmodule.cnf`; document the checker command with its three check IDs and status meanings; include the verbatim disclaimer.

- [ ] **Step 4: Run the tests**

Run: `python3 scripts/test-fips-host-config-check.py`
Expected: PASS — 6 tests, 0 failures.

- [ ] **Step 5: Commit**

```bash
git add docs/operations/fips-host-configuration.md docs/examples/fips/openssl.cnf.example scripts/test-fips-host-config-check.py
git commit -m "docs(fips): add opt-in host kernel and OpenSSL FIPS guidance"
```

---

### Task 3: Wire the checker into the test suite and records

**Files:**
- Modify: `Makefile`
- Modify: `docs/development/fips-build.md`
- Modify: `docs/operations/fips-runtime-validation.md`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Consumes: checker CLI and docs from Tasks 1–2.
- Produces: `make test-fips-scripts` runs the new test runner; docs link the new guidance; tracker FP-16/FP-17 marked `Complete` with notes describing the honest scope.

- [ ] **Step 1: Wire the test runner into Make**

Add `@python3 scripts/test-fips-host-config-check.py` to the `test-fips-scripts` target in `Makefile` after the Cedar tests.

- [ ] **Step 2: Link the guidance from existing docs**

Add a short "Host-level FIPS configuration" subsection to `docs/development/fips-build.md` linking `../operations/fips-host-configuration.md`, stating that it is opt-in customer-host guidance and makes no system-FIPS claim for images or binaries, and repeating the verbatim disclaimer. Add a pointer in `docs/operations/fips-runtime-validation.md` to the same doc and to `scripts/fips-host-config-check.py` as an optional, read-only observation command.

- [ ] **Step 3: Update the tracker rows**

Change only FP-16 and FP-17 to `Complete`; notes: docs at `docs/operations/fips-host-configuration.md` with read-only checker, explicitly opt-in and no system-FIPS claim for ZTA Core images/binaries.

- [ ] **Step 4: Verify the whole branch**

Run: `bash -c 'python3 scripts/test-fips-host-config-check.py && make test-fips-scripts && make test-unit && cargo test --manifest-path cedar-evaluator/Cargo.toml && python3 scripts/test-fips-image-inventory.py && python3 scripts/test-fips-evidence-report.py && git diff --check'`
Expected: all green; no forbidden Go crypto setting introduced.

- [ ] **Step 5: Commit**

```bash
git add Makefile docs/development/fips-build.md docs/operations/fips-runtime-validation.md engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "chore(fips): wire host config guidance into tests and docs"
```
