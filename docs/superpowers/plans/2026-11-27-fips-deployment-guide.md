# FIPS Deployment Guide Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Publish an end-to-end FIPS deployment guide (FP-19) with a claim-guard test so its commands and compliance posture stay honest.

**Architecture:** One Markdown guide assembles the existing build, host-config, runtime, and evidence steps into an ordered operator path; a Python unittest reads the guide and verifies commands, links, disclaimer, status vocabulary, and absence of overclaims. Nothing changes the build path, chart values, or runtime behavior.

**Tech Stack:** Python 3 standard library (`unittest`, `re`, `pathlib`), Markdown, GNU Make.

**Spec:** `docs/superpowers/specs/2026-11-27-fips-deployment-guide-design.md`

## Global Constraints

- Go floor `1.26.12`; FIPS module `GOFIPS140=v1.26.0`; no `GOEXPERIMENT=boringcrypto`, `-tags=boringcrypto`, or shipped `GODEBUG=fips140=on/only`.
- Status vocabulary exactly `pass|fail|unknown|not_observed|not_applicable`; never upgrade `unknown`/`not_observed` to `pass`.
- Verbatim disclaimer: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- No claim that ZTA Core images, binaries, or the complete system are system-FIPS validated; no claim that CAVP vectors ran or passed.
- Only commands that exist in this repository may be shown as runnable; pending work (FP-18 CAVP, FP-20 lab quote, FP-23 full-stack deploy) must be labeled pending.

## Review Focus

- **Guide names a command that does not exist** — a reasonable operator copying it gets a shell error; `test_guide_names_real_commands` in Task 1 checks every `make <target>` and `python3 scripts/<file>.py` against the repo.
- **Guide overclaims system FIPS or CAVP results** — a reasonable reader could treat the deployment as certified; `test_no_overclaim` in Task 1 checks forbidden phrases.
- **Guide links a runbook that is not there** — a reasonable operator hits a 404; `test_guide_links_existing_runbooks` in Task 1 resolves every relative Markdown link.
- **Disclaimer or status vocabulary drifts** — downstream evidence becomes ambiguous; `test_guide_exists_and_has_disclaimer_and_vocabulary` in Task 1 pins exact strings.
- **Pending work written as available** — a reasonable operator expects CAVP results that do not exist; `test_pending_items_marked_pending` in Task 1 requires FP-18 to appear with a pending marker.

---

### Task 1: Guide and claim-guard test

**Files:**
- Create: `docs/operations/fips-deployment-guide.md`
- Create: `scripts/test-fips-deployment-guide.py`

**Interfaces:**
- Consumes: existing commands in `Makefile`; existing docs under `docs/development/` and `docs/operations/`.
- Produces: `python3 scripts/test-fips-deployment-guide.py` — a unittest runner that exits nonzero if any claim-guard assertion fails.
- Produces: guide path `docs/operations/fips-deployment-guide.md` referenced by Task 2 links and tracker notes.

- [ ] **Step 1: Write the failing test**

Create `scripts/test-fips-deployment-guide.py` with `unittest`, `re`, and `pathlib`. Set `ROOT = Path(__file__).resolve().parent.parent`, `GUIDE = ROOT / "docs/operations/fips-deployment-guide.md"`, `DISCLAIMER` to the verbatim string from Global Constraints, `STATUSES` to the five exact status strings, and `FORBIDDEN` to the tuple:
`"system-FIPS certified"`, `"FIPS 140-3 certified system"`, `"images are FIPS validated"`, `"CAVP tests pass"`, `"CAVP vectors pass"`, `"GOEXPERIMENT=boringcrypto"`, `"-tags=boringcrypto"`, `"GODEBUG=fips140=on"`, `"GODEBUG=fips140=only"`.

Write five test methods:

  - `test_guide_exists_and_has_disclaimer_and_vocabulary`: assert `GUIDE.is_file()` with a clear message, read the text, assert `DISCLAIMER in text`, and assert each string in `STATUSES` appears in the text.
  - `test_guide_names_real_commands`: read the text; assert each of `make build-fips`, `make verify-fips`, `make fips-image-inventory`, `make fips-evidence-report`, `make fips-evidence-oscal`, `make fips-runtime-smoke`, `python3 scripts/fips-host-config-check.py`, `python3 scripts/fips-evidence-report.py` appears as a substring. Then extract `re.findall(r"make\s+([a-zA-Z][a-zA-Z0-9_-]*)", text)` and assert every target name matches `r"^" + re.escape(target) + r":"` in `Makefile` read text; extract `re.findall(r"python3\s+(scripts/[a-zA-Z0-9_./-]+\.py)", text)` and assert each path exists under `ROOT`.
  - `test_guide_links_existing_runbooks`: assert the strings `fips-build.md`, `fips-runtime-validation.md`, and `fips-host-configuration.md` appear in the text; for each `re.findall(r"\]\(([^)#]+\.md)\)", text)`, assert `(GUIDE.parent / link).resolve().is_file()`.
  - `test_no_overclaim`: assert none of the strings in `FORBIDDEN` appears in the text.
  - `test_pending_items_marked_pending`: assert `"FP-18"` in the text and either `"pending"` or `"not available"` in the text.

Run: `python3 scripts/test-fips-deployment-guide.py`
Expected: FAIL — guide does not exist yet.

- [ ] **Step 2: Write the deployment guide**

Create `docs/operations/fips-deployment-guide.md` with these level-2 sections in order: `## Purpose and scope`, `## Prerequisites`, `## 1. Build and verify`, `## 2. Image inventory and build evidence`, `## 3. Optional host configuration`, `## 4. Deploy to a FIPS profile`, `## 5. Runtime observation`, `## 6. Evidence and OSCAL`, `## Interpreting statuses`, `## Pending work and limitations`.

Content requirements:
- Purpose states the guide is an end-to-end operator path and links to `../development/fips-build.md`, `fips-runtime-validation.md`, and `fips-host-configuration.md` using relative Markdown links.
- Prerequisites list Go `1.26.12+`, `python3`, `bash`, `openssl`, Docker/Podman, and `kubectl`/`helm`/`kind` for the smoke path; state that FIPS mode uses `GOFIPS140=v1.26.0` and that the standard build is unchanged.
- Section 1 shows `make build-fips` and `make verify-fips`.
- Section 2 shows `make fips-image-inventory` and `python3 scripts/fips-evidence-report.py --build-report dist/fips-build-report.json --image-inventory dist/fips-image-inventory.json --output dist/fips-evidence.json` (match the existing invocation shape in `docs/development/fips-build.md`).
- Section 3 points to the host guide and shows `python3 scripts/fips-host-config-check.py --grub /etc/default/grub --openssl-config /etc/ssl/openssl.cnf --output dist/fips-host-config-check.json`; state it is read-only and makes no system-FIPS claim.
- Section 4 describes the kind smoke profile using commands already present in `docs/operations/fips-runtime-validation.md`, and states that the full-stack deploy target is pending FP-23. Do not write a `make <target>` token for a target that does not exist — the claim-guard test checks every `make` token against `Makefile`.
- Section 5 shows `make fips-runtime-smoke` in observe mode and points to the runtime runbook for TLS probes and upstream checks.
- Section 6 shows `make fips-evidence-oscal` and `python3 scripts/fips-evidence-report.py` as the merge/evidence step.
- Interpreting statuses lists all five statuses exactly and says `unknown`/`not_observed` are never upgraded to `pass`.
- Pending work states FP-18 CAVP automation is not available, FP-20 lab quote is budget-dependent, and upstream FIPS capability stays `unknown` without vendor attestation.
- End with the verbatim disclaimer on its own line.

Do not write any forbidden string from the test's `FORBIDDEN` tuple into the guide.

- [ ] **Step 3: Run the tests**

Run: `python3 scripts/test-fips-deployment-guide.py`
Expected: PASS — 5 tests, 0 failures.

- [ ] **Step 4: Commit**

```bash
git add docs/operations/fips-deployment-guide.md scripts/test-fips-deployment-guide.py
git commit -m "docs(fips): add end-to-end deployment guide with claim guards"
```

---

### Task 2: Wire the guard into tests and records

**Files:**
- Modify: `Makefile`
- Modify: `docs/development/fips-build.md`
- Modify: `docs/operations/fips-runtime-validation.md`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Consumes: test runner and guide path from Task 1.
- Produces: `make test-fips-scripts` runs the new guard; existing docs link to the guide; FP-19 marked `Complete`.

- [ ] **Step 1: Wire the guard into Make**

Add `@python3 scripts/test-fips-deployment-guide.py` to the `test-fips-scripts` target in `Makefile` immediately after `@python3 scripts/test-fips-host-config-check.py`.

- [ ] **Step 2: Link the guide from existing docs**

In `docs/development/fips-build.md`, add a sentence under `## Runtime validation` linking `../operations/fips-deployment-guide.md` as the end-to-end operator path. In `docs/operations/fips-runtime-validation.md`, add a sentence under `## Purpose` linking `fips-deployment-guide.md` as the end-to-end path. Keep both statements scoped to observations and avoid any forbidden phrase from Task 1's `FORBIDDEN` tuple.

- [ ] **Step 3: Update the tracker row**

Change only FP-19 to `Complete`; acceptance-criteria cell: `docs/operations/fips-deployment-guide.md`; notes cell: end-to-end guide with claim-guard test; CAVP automation FP-18 still pending, no system-FIPS or CAVP claim. Leave FP-18, FP-20, and FP-23 statuses unchanged.

- [ ] **Step 4: Verify the whole branch**

Run: `bash -c 'python3 scripts/test-fips-deployment-guide.py && python3 scripts/test-fips-host-config-check.py && make test-fips-scripts && make test-unit && cargo test --manifest-path cedar-evaluator/Cargo.toml && python3 scripts/test-fips-image-inventory.py && python3 scripts/test-fips-evidence-report.py && git diff --check'`
Expected: all green; no forbidden Go crypto setting introduced.

- [ ] **Step 5: Commit**

```bash
git add Makefile docs/development/fips-build.md docs/operations/fips-runtime-validation.md engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "chore(fips): wire deployment guide guard into tests and docs"
```
