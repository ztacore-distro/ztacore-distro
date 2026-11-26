# FIPS Sprint 2 — Upstream Runtime Validation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Close the remaining FIPS Sprint 2 gaps (FP-06–FP-10) by validating upstream SPIRE configuration and workload identity at runtime, recording owned-CLI and operator-TLS observations honestly, and wiring those observations into CI and evidence.

**Architecture:** Extend the existing evidence pipeline (`fips-image-inventory.py` → `fips-evidence-report.py` → `fips-evidence-to-oscal.py`) with SPIRE L1 config facts, and extend `fips-runtime-smoke.sh` with owned-CLI L2 markers, explicit operator TLS `not_observed` checks, and an optional SPIRE workload-API probe. A new best-effort probe script handles the SPIRE socket check with its own fake-kubectl tests. CI and the runbook consume the new flags. No new Go code and no CRD changes.

**Tech Stack:** Bash, Python 3 (`unittest`), Helm values, GitHub Actions; Go only for the already-built `ztactl` binary.

**Spec:** `docs/superpowers/specs/2026-11-22-fips-runtime-validation-design.md`

## Global Constraints

- Go toolchain floor: **1.26.12**. FIPS module version: **`v1.26.0`** (verbatim; no aliases).
- Build setting: `GOFIPS140=v1.26.0`, build-time only. No `GOEXPERIMENT=boringcrypto`, no `-tags=boringcrypto`.
- Never set `GODEBUG=fips140=on` or `GODEBUG=fips140=only` in shipped images/manifests.
- Status vocabulary is exactly `pass|fail|unknown|not_observed|not_applicable`. `unknown` and `not_observed` must never be upgraded to `pass`.
- Every generated report includes verbatim: "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system."
- Upstream components are never marked FIPS-compliant without vetted image provenance/vendor attestation.
- Standard (non-FIPS) build and deploy path stays unchanged.

## Review Focus

1. SPIRE `caKeyType` is missing or non-approved (e.g. `RSA_1024`) → the L1 check must be `fail` in strict mode, never `pass`.
2. Upstream pod exists but has no digest/provenance → component stays `unknown`, never `pass`, even after runtime checks merge.
3. SPIRE agent socket cannot be observed (no pod, RBAC denial, `kubectl` absent) → `not_observed`, never `pass`; an actual missing socket after successful exec → `fail`.
4. `bin/fips/ztactl` absent → `not_observed`, never `pass`; present with `fipsEnabled:false` or version mismatch → `fail`.
5. Owned operators expose no custom TLS endpoint → an explicit `not_observed` TLS-observability check must be recorded, not silently skipped.

---

### Task 1: Emit SPIRE config facts from the image inventory

**Files:**
- Modify: `scripts/fips-image-inventory.py`
- Test: `scripts/test-fips-image-inventory.py` (create)

**Interfaces:**
- Consumes: `load_yaml(path)` in `scripts/fips-image-inventory.py`.
- Produces: each inventory image may carry `config: {caKeyType: <string>}`. `spire-server` gets this from `spire.server.caKeyType` of the last values file supplied.

- [ ] **Step 1: Write the failing test**

Create `scripts/test-fips-image-inventory.py`:

```python
import json, subprocess, tempfile, unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "fips-image-inventory.py"

class FipsImageInventoryTest(unittest.TestCase):
    def test_spire_config_key_type_is_emitted(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            values = td / "values.yaml"
            values.write_text('spire:\n  server:\n    caKeyType: "EC_P384"\n')
            out = td / "inventory.json"
            p = subprocess.run(["python3", str(SCRIPT), "--values", str(values), "--output", str(out)],
                               capture_output=True, text=True)
            self.assertEqual(p.returncode, 0, p.stdout + p.stderr)
            images = json.loads(out.read_text())["images"]
            spire = next(i for i in images if i["component"] == "spire-server")
            self.assertEqual(spire["config"]["caKeyType"], "EC_P384")

    def test_missing_config_key_type_is_null(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            values = td / "values.yaml"
            values.write_text('spire:\n  enabled: true\n')
            out = td / "inventory.json"
            p = subprocess.run(["python3", str(SCRIPT), "--values", str(values), "--output", str(out)],
                               capture_output=True, text=True)
            self.assertEqual(p.returncode, 0, p.stdout + p.stderr)
            spire = next(i for i in json.loads(out.read_text())["images"]
                         if i["component"] == "spire-server")
            self.assertIsNone(spire["config"]["caKeyType"])
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `python3 scripts/test-fips-image-inventory.py -v`
Expected: FAIL (`KeyError: 'config'`).

- [ ] **Step 3: Implement the config fact collector**

In `scripts/fips-image-inventory.py`, add a function `spire_config_facts(data: dict) -> dict` returning `{"caKeyType": <str|None>}` from `data["spire"]["server"]["caKeyType"]`, and apply it to the `spire-server` inventory entry built in the `upstream` loop. Missing/non-dict values must yield `None`, never an exception.

- [ ] **Step 4: Run the test to verify it passes**

Run: `python3 scripts/test-fips-image-inventory.py -v`
Expected: PASS (2 tests).

- [ ] **Step 5: Commit**

```bash
git add scripts/fips-image-inventory.py scripts/test-fips-image-inventory.py
git commit -m "feat(fips): emit SPIRE config facts in image inventory"
```

---

### Task 2: Add the SPIRE config L1 check to the evidence report

**Files:**
- Modify: `scripts/fips-evidence-report.py`
- Test: `scripts/test-fips-evidence-report.py`

**Interfaces:**
- Consumes: inventory image object from Task 1 (`config.caKeyType`).
- Produces: check id `spire-server.config.caKeyType`, level `L1`, expected value `one of EC_P256, EC_P384, RSA_2048, RSA_4096`; status `pass|fail|unknown`.

- [ ] **Step 1: Write failing tests**

Append to `FipsEvidenceReportTest`:

```python
    def test_spire_config_check_passes_for_approved_key_type(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            build, inv = self._write_base(td)
            inv_data = json.loads(inv.read_text())
            next(i for i in inv_data["images"] if i["component"] == "spire-server")["config"] = {"caKeyType": "EC_P384"}
            inv.write_text(json.dumps(inv_data))
            out = td / "evidence.json"
            subprocess.run(["python3", str(SCRIPT), "--build-report", str(build),
                            "--image-inventory", str(inv), "--output", str(out)], check=True)
            check = next(c for c in json.loads(out.read_text())["checks"]
                         if c["id"] == "spire-server.config.caKeyType")
            self.assertEqual(check["status"], "pass")
            self.assertEqual(check["level"], "L1")

    def test_spire_config_check_fails_for_non_fips_key_type(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            build, inv = self._write_base(td)
            inv_data = json.loads(inv.read_text())
            next(i for i in inv_data["images"] if i["component"] == "spire-server")["config"] = {"caKeyType": "RSA_1024"}
            inv.write_text(json.dumps(inv_data))
            out = td / "evidence.json"
            subprocess.run(["python3", str(SCRIPT), "--build-report", str(build),
                            "--image-inventory", str(inv), "--output", str(out)], check=True)
            data = json.loads(out.read_text())
            check = next(c for c in data["checks"] if c["id"] == "spire-server.config.caKeyType")
            self.assertEqual(check["status"], "fail")
            status = next(c for c in data["components"] if c["name"] == "spire-server")["status"]
            self.assertNotEqual(status, "pass")

    def test_spire_config_check_is_unknown_when_absent(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            build, inv = self._write_base(td)
            out = td / "evidence.json"
            subprocess.run(["python3", str(SCRIPT), "--build-report", str(build),
                            "--image-inventory", str(inv), "--output", str(out)], check=True)
            check = next(c for c in json.loads(out.read_text())["checks"]
                         if c["id"] == "spire-server.config.caKeyType")
            self.assertEqual(check["status"], "unknown")
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `python3 scripts/test-fips-evidence-report.py -v`
Expected: FAIL (`StopIteration` / no `spire-server.config.caKeyType` check).

- [ ] **Step 3: Implement the check**

In `scripts/fips-evidence-report.py`, define `SPIRE_APPROVED_KEY_TYPES = ("EC_P256", "EC_P384", "RSA_2048", "RSA_4096")` and a function `spire_config_check(img: dict) -> dict` returning the check dict with `level: "L1"`, `expected: ", ".join(SPIRE_APPROVED_KEY_TYPES)`, observed = `config.caKeyType` or `None`, status `pass` only when the observed value is in the approved tuple, `fail` when a value is present and not approved, `unknown` when absent. Call it in the inventory loop for `name == "spire-server"` and append the result to `checks`. Do not change the component status from `unknown` to `pass` based on this check.

- [ ] **Step 4: Run tests to verify they pass**

Run: `python3 scripts/test-fips-evidence-report.py -v`
Expected: PASS (5 tests).

- [ ] **Step 5: Commit**

```bash
git add scripts/fips-evidence-report.py scripts/test-fips-evidence-report.py
git commit -m "feat(fips): add SPIRE config L1 check to evidence report"
```

---

### Task 3: Record owned-CLI and operator TLS observations in runtime smoke

**Files:**
- Modify: `scripts/fips-runtime-smoke.sh`
- Test: `scripts/test-fips-runtime-smoke.sh`

**Interfaces:**
- Consumes: optional `--fips-binary <path>` CLI flag (default empty).
- Produces: checks `ztactl.runtime.fips` (L2) and `<operator>.runtime.tls-observability` (L2) in `dist/fips-runtime-smoke.json`.
- Env handed to embedded Python: `FIPS_BINARY`.

- [ ] **Step 1: Write failing tests**

Append to `scripts/test-fips-runtime-smoke.sh`:

```bash
# Owned CLI marker: pass / fail / not_observed
TMP8=$(mktemp -d)
trap 'rm -rf "$TMP" "$TMP2" "$TMP3" "$TMP4" "$TMP5" "$TMP6" "$TMP7" "$TMP8"' EXIT
cat > "$TMP8/kubectl" <<'K'
#!/usr/bin/env bash
if [[ "$1" == "get" && "$2" == "pods" ]]; then exit 0; fi
exit 1
K
cat > "$TMP8/fips-ztactl" <<'B'
#!/usr/bin/env bash
echo '{"fipsEnabled":true,"fipsVersion":"v1.26.0"}'
B
chmod +x "$TMP8/kubectl" "$TMP8/fips-ztactl"
PATH="$TMP8:$PATH"
out8="$TMP8/out.json"
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode strict --output "$out8" \
  --namespace ztacore-system --expected-version v1.26.0 \
  --fips-binary "$TMP8/fips-ztactl" >/dev/null || true
python3 - <<'PY' "$out8"
import json,sys
d=json.load(open(sys.argv[1]))
by={c['id']:c for c in d['checks']}
assert by['ztactl.runtime.fips']['status']=='pass', by['ztactl.runtime.fips']
tls=[c for c in d['checks'] if c['id'].endswith('.runtime.tls-observability')]
assert len(tls)==3, tls
assert all(c['status']=='not_observed' for c in tls), tls
print('ok')
PY

out9="$TMP8/out9.json"
bash "$ROOT_DIR/scripts/fips-runtime-smoke.sh" --mode observe --output "$out9" \
  --namespace ztacore-system --expected-version v1.26.0 >/dev/null
python3 - <<'PY' "$out9"
import json,sys
d=json.load(open(sys.argv[1]))
by={c['id']:c for c in d['checks']}
assert by['ztactl.runtime.fips']['status']=='not_observed', by['ztactl.runtime.fips']
print('ok')
PY
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `bash scripts/test-fips-runtime-smoke.sh`
Expected: FAIL on unknown argument `--fips-binary`.

- [ ] **Step 3: Implement the new checks**

In `scripts/fips-runtime-smoke.sh`:
- Add `FIPS_BINARY=""` and a `--fips-binary)` case that sets it; add the flag to `--help`.
- Export `FIPS_BINARY` alongside `TLS_TARGETS_CSV`.
- In the embedded Python, for each `comp` in `components`, append a check with id `f"{comp}.runtime.tls-observability"`, level `L2`, expected `"explicit TLS endpoint observation"`, observed `"no custom TLS endpoint in operator entrypoint"`, status `"not_observed"`, reason `"Operator exposes no custom TLS server; cluster-level TLS probes are authoritative"`.
- After the component loop, append `ztactl.runtime.fips`: if `FIPS_BINARY` is a readable file, run `[FIPS_BINARY, "version", "--json"]`, parse JSON `fipsEnabled` and `fipsVersion`;
  status `pass` only when both are true and equal to `expected`; `fail` on a readable but false/mismatched result or unparseable output; `not_observed` when `FIPS_BINARY` is empty or missing.
- Add the `ztactl` result to `results` so it appears in `components`.

- [ ] **Step 4: Run the test to verify it passes**

Run: `bash scripts/test-fips-runtime-smoke.sh`
Expected: PASS (all `ok` lines, exit 0).

- [ ] **Step 5: Commit**

```bash
git add scripts/fips-runtime-smoke.sh scripts/test-fips-runtime-smoke.sh
git commit -m "feat(fips): record owned CLI and operator TLS observations"
```

---

### Task 4: Add a best-effort SPIRE workload-API probe

**Files:**
- Create: `scripts/fips-spire-svid-probe.sh`
- Create: `scripts/test-fips-spire-svid-probe.sh`
- Modify: `scripts/fips-runtime-smoke.sh`
- Modify: `Makefile`

**Interfaces:**
- Probe CLI: `--namespace <ns>` (default `spire`), `--output <file>` (default `dist/fips-spire-svid-probe.json`). Emits one check with id `spire-agent.workload-api.socket`, level `L2`.
- Smoke CLI gains `--spire-namespace <ns>` (default `spire`); it invokes the probe with `ROOT_DIR` as cwd and merges the probe's check into the smoke report.
- Makefile `test-fips-scripts` gains `bash scripts/test-fips-spire-svid-probe.sh`.

- [ ] **Step 1: Write the failing probe tests**

Create `scripts/test-fips-spire-svid-probe.sh` with three fake-kubectl cases:
1. `get pods -n spire -o name` prints `pod/spire-agent-abc`; `exec ... -- test -S /run/spire/sockets/agent.sock` exits 0 → `status == "pass"`.
2. same pod listing, `exec` exits 1 → `status == "fail"`.
3. empty pod listing, and a fourth case with no `kubectl` on `PATH` → `status == "not_observed"`.

Each case writes a temp JSON via `bash "$ROOT_DIR/scripts/fips-spire-svid-probe.sh" --namespace spire --output <tmp>` and asserts the check id, level `L2`, and expected status with `python3`.

- [ ] **Step 2: Run the tests to verify they fail**

Run: `bash scripts/test-fips-spire-svid-probe.sh`
Expected: FAIL (script missing).

- [ ] **Step 3: Implement the probe**

Create `scripts/fips-spire-svid-probe.sh`: bash arg parser (`--namespace`, `--output`, `--help`), `mkdir -p "$(dirname "$OUTPUT")"`, then an embedded Python block that:
- runs `kubectl get pods -n <ns> -o name`, selects names starting with `spire-agent-`;
- when none found → `not_observed`, reason `spire-agent pod not found`;
- when found → `kubectl exec -n <ns> <pod> -- test -S /run/spire/sockets/agent.sock`; exit 0 → `pass`, non-zero with a completed process → `fail`, missing `kubectl`/spawn error → `not_observed`;
- writes `{"schemaVersion":1,"generatedAt":<UTC Z>,"checks":[<check>],"disclaimer":<verbatim>}`;
- prints `fips-spire-svid-probe: wrote <output>`.

Mirror the disclaimer string from `scripts/fips-runtime-smoke.sh` verbatim.

- [ ] **Step 4: Run the probe tests to verify they pass**

Run: `bash scripts/test-fips-spire-svid-probe.sh`
Expected: PASS (all cases `ok`).

- [ ] **Step 5: Wire the probe into smoke**

Modify `scripts/fips-runtime-smoke.sh`: add `SPIRE_NS="spire"` and `--spire-namespace)`; export `SPIRE_NS`. Inside the embedded Python, before the summary is built, run `[ROOT_DIR/scripts/fips-spire-svid-probe.sh, --namespace, SPIRE_NS, --output, <dirname(out)>/fips-spire-svid-probe.json]` with `capture_output=True`; on success load its JSON and append each `checks[]` entry (defaulting missing status to `not_observed`) to `checks` and `results`; on any failure append a single `not_observed` check with id `spire-agent.workload-api.socket` and reason `probe unavailable`.

- [ ] **Step 6: Run the smoke tests to verify no regression**

Run: `bash scripts/test-fips-runtime-smoke.sh`
Expected: PASS; existing strict-mode tests still pass because `not_observed` does not trigger strict failure.

- [ ] **Step 7: Wire the probe tests into Make and commit**

Add `@bash scripts/test-fips-spire-svid-probe.sh` to the `test-fips-scripts` target in `Makefile`.

```bash
git add scripts/fips-spire-svid-probe.sh scripts/test-fips-spire-svid-probe.sh scripts/fips-runtime-smoke.sh Makefile
git commit -m "feat(fips): add best-effort SPIRE workload API probe"
```

---

### Task 5: Wire the new observations into CI and documentation

**Files:**
- Modify: `.github/workflows/fips-runtime.yaml`
- Modify: `docs/operations/fips-runtime-validation.md`
- Modify: `docs/development/fips-build.md`
- Modify: `engineering/P0_SPRINT_TRACKER.xlsx.md`

**Interfaces:**
- Consumes: `--fips-binary`, `--spire-namespace`, `--upstream-component` from `scripts/fips-runtime-smoke.sh`; `--runtime-report` from `scripts/fips-evidence-report.py`; `ztactl fips check --runtime-report --json`.
- Produces: CI artifacts include `dist/fips-spire-svid-probe.json`; FP-06–FP-10 notes reflect the new checks.

- [ ] **Step 1: Write a failing verification test**

Create a temporary check (not committed) that the workflow contains the new flags:

```bash
grep -q -- '--fips-binary bin/fips/ztactl' .github/workflows/fips-runtime.yaml
grep -q -- '--upstream-component spire-server=spire' .github/workflows/fips-runtime.yaml
grep -q -- 'fips-spire-svid-probe.json' .github/workflows/fips-runtime.yaml
```

Run it now.
Expected: FAIL (non-zero, no matches).

- [ ] **Step 2: Update the workflow**

In `.github/workflows/fips-runtime.yaml`:
- Add `--fips-binary bin/fips/ztactl`, `--spire-namespace spire`, `--upstream-component spire-server=spire`, `--upstream-component spire-agent=spire`, and `--upstream-component gatekeeper-controller-manager=gatekeeper-system` to the `bash scripts/fips-runtime-smoke.sh` invocation.
- Add a step after the smoke run: `bin/fips/ztactl fips check --runtime-report dist/fips-runtime-smoke.json --json` (use `if: always()` and guard with `if [ -f ... ]`, matching the existing step style).
- Add `dist/fips-spire-svid-probe.json` to the upload-artifact path list.

- [ ] **Step 3: Verify the workflow check passes**

Re-run the Step 1 grep command.
Expected: PASS (exit 0). Also run `python3 -c 'import yaml,sys; yaml.safe_load(open(".github/workflows/fips-runtime.yaml"))'`.

- [ ] **Step 4: Update the docs and tracker**

In `docs/operations/fips-runtime-validation.md`, add a short "Upstream SPIRE checks" subsection documenting `caKeyType` L1 evaluation, the workload-API socket probe, and that `unknown`/`not_observed` are never success; add `dist/fips-spire-svid-probe.json` to the artifact list. In `docs/development/fips-build.md`, extend the CI-artifact bullet list with the SPIRE probe artifact and one line on `--fips-binary`. In `engineering/P0_SPRINT_TRACKER.xlsx.md`, update FP-06, FP-07, FP-08, FP-09, and FP-10 notes to reference the new checks and mark FP-10 Complete.

- [ ] **Step 5: Run the full FIPS script suite**

Run: `make test-fips-scripts && make test-unit`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add .github/workflows/fips-runtime.yaml docs/operations/fips-runtime-validation.md docs/development/fips-build.md engineering/P0_SPRINT_TRACKER.xlsx.md
git commit -m "feat(fips): wire upstream runtime observations into CI and docs"
```
