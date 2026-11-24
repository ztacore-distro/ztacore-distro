# FIPS TLS/Cipher Runtime Probes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Add best-effort TLS/cipher runtime probe scripts and wire them into FIPS evidence/runtime smoke outputs so owned and upstream components report explicit `pass|fail|unknown|not_observed` crypto observations.

**Architecture:** Extend existing probe/evidence scripts with read-only TLS checks (`openssl s_client`/kubectl port-forward/exec where available) and normalize results into the existing FIPS evidence schema. Do not claim pass when endpoints are inaccessible; record `not_observed` with reason. Keep production config unchanged.

**Tech Stack:** Bash, Python 3, kubectl, openssl, existing FIPS evidence scripts, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md` (Sections 2, 3, 4, 5; rollout items 5-6).

**Status:** Implemented and verified on 2026-11-24. Core deliverables present (`scripts/fips-tls-probe.sh`, `scripts/test-fips-tls-probe.sh`, runtime smoke integration, evidence merge, workflow inputs, docs). Tests pass (8 passed, 0 failed).

## Global Constraints

- Toolchain floor: Go **1.26.12** — Go Cryptographic Module v1.26.0 (CMVP cert #5581) is only complete from that release; earlier 1.26.x links an earlier iteration.
- FIPS module version pinned verbatim to `v1.26.0`; no `latest`, `inprocess`, or `certified` aliases.
- `GOFIPS140` is a **build-time** setting. Do not add `GODEBUG=fips140=on` to production images; it is only for audit testing.
- `GODEBUG=fips140=only` is a **test-only** mode (crashes by design) and must never reach a shipped image.
- The legacy `-tags=boringcrypto` / `GOEXPERIMENT=boringcrypto` path is unsupported and incompatible with native mode; do not introduce it.
- Standard builds must remain standard: no FIPS build settings in `bin/manager`, `bin/ztactl`, or their CI artifacts.
- Evidence must be honest: report observed facts only; never claim whole-system FIPS 140-3 certification.

## Review Focus

- **No false positives on unreachable endpoints** — TLS probe failures caused by missing RBAC/port-forward/openssl must be `not_observed`/`unknown`, not `pass`. Test: fixture with unavailable command returns not_observed.
- **No cluster mutation** — probes use read-only kubectl/openssl commands only. Test: grep scripts for apply/delete/patch/set.
- **FIPS cipher policy explicit** — allowed cipher/protocol set is codified in script/config and reported in evidence. Test: unit fixture marks non-approved protocol/cipher as fail.
- **Runtime smoke integration stable** — fips-runtime-smoke/fips-runtime workflow still succeeds in observe mode when probes are not observable. Test: smoke fixture with not_observed.
- **No GODEBUG fips140=only in shipped workflows/manifests**. Test: grep.

---

### Task 1: TLS probe helper script

**Files:**
- Create: `scripts/fips-tls-probe.sh`
- Create: `scripts/test-fips-tls-probe.sh`

**Interfaces:**
- Consumes: target host:port or `--kubectl-port-forward ns/svc:port`, expected min TLS, allowed cipher regex/list.
- Produces: JSON check object with `status`, `observed`, `reason`, `protocol`, `cipher`.

- [x] **Step 1: Write failing test fixture**
- [x] **Step 2: Run test to verify fail**
- [x] **Step 3: Implement read-only probe using openssl/kubectl port-forward; return not_observed when tools/endpoints unavailable**
- [x] **Step 4: Run test pass**
- [x] **Step 5: Commit**

### Task 2: Wire probes into runtime smoke and evidence

**Files:**
- Modify: `scripts/fips-runtime-smoke.sh`
- Modify: `scripts/fips-evidence-report.py`
- Modify: `scripts/test-fips-runtime-smoke.sh`
- Modify: `scripts/test-fips-evidence-report.py`

**Interfaces:**
- Produces: runtime smoke and evidence include TLS/cipher checks with explicit statuses.

- [x] **Step 1: Add failing tests for TLS check inclusion**
- [x] **Step 2: Run tests to verify fail**
- [x] **Step 3: Implement additive TLS check merge/reporting**
- [x] **Step 4: Run tests pass**
- [x] **Step 5: Commit**

### Task 3: Workflow/docs/tracker updates

**Files:**
- Modify: `.github/workflows/fips-runtime.yaml`
- Modify: `docs/development/fips-build.md`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Produces: workflow runs TLS probes in best-effort mode; docs and tracker reflect FP-06/07/09 progress.

- [x] **Step 1: Update workflow/docs**
- [x] **Step 2: Validate YAML and grep for fips140=only**
- [x] **Step 3: `git diff --check`**
- [x] **Step 4: Commit**