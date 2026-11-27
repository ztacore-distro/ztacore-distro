import json
import subprocess
import tempfile
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "fips-evidence-report.py"


class FipsEvidenceReportTest(unittest.TestCase):
    def _write_base(self, td: Path):
        build = td / "build.json"
        inv = td / "inventory.json"
        build.write_text(json.dumps({
            "schemaVersion": 1,
            "generatedAt": "2026-11-22T00:00:00Z",
            "gitSha": "abc123",
            "goVersion": "go1.26.12",
            "fipsModuleVersion": "v1.26.0",
            "binaries": [
                {"path": "bin/fips/ztactl", "sha256": "deadbeef", "goFips140": "v1.26.0"}
            ],
        }))
        inv.write_text(json.dumps({
            "images": [
                {"component": "ztactl", "repository": "ghcr.io/ztacore-distro/ztactl", "tag": "fips"},
                {"component": "spire-server", "repository": "ghcr.io/spiffe/spire-server", "tag": "1.11.0"},
            ]
        }))
        return build, inv

    def test_generates_report_with_disclaimer_and_statuses(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            build, inv = self._write_base(td)
            out = td / "evidence.json"
            proc = subprocess.run([
                "python3", str(SCRIPT),
                "--build-report", str(build),
                "--image-inventory", str(inv),
                "--output", str(out),
                "--profile", "fips",
                "--chart-version", "0.1.8-gtm",
            ], capture_output=True, text=True)
            self.assertEqual(proc.returncode, 0, proc.stdout + proc.stderr)
            data = json.loads(out.read_text())
            self.assertEqual(data["schemaVersion"], 1)
            self.assertIn("does not constitute FIPS 140-3 certification", data["disclaimer"])
            self.assertEqual(data["profile"], "fips")
            statuses = {c["name"]: c["status"] for c in data["components"]}
            self.assertEqual(statuses["ztactl"], "pass")
            self.assertEqual(statuses["spire-server"], "unknown")

    def test_merges_runtime_report_statuses(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            build, inv = self._write_base(td)
            runtime = td / "runtime.json"
            runtime.write_text(json.dumps({
                "schemaVersion": 1,
                "checks": [
                    {"id": "ztactl.runtime.fips", "component": "ztactl", "level": "L2", "expected": "v1.26.0", "observed": "ok", "status": "pass"},
                    {"id": "tls.127.0.0.1.443", "component": "tls-endpoint", "level": "L2", "expected": "TLSv1.2+", "observed": "TLSv1.3 TLS_AES_256_GCM_SHA384", "status": "fail", "reason": "policy mismatch"},
                    {"id": "upstream.probe", "component": "spire-server", "level": "L2", "expected": "probe", "observed": "n/a", "status": "not_observed"},
                ],
            }))
            out = td / "evidence.json"
            proc = subprocess.run([
                "python3", str(SCRIPT),
                "--build-report", str(build),
                "--image-inventory", str(inv),
                "--runtime-report", str(runtime),
                "--output", str(out),
            ], capture_output=True, text=True)
            self.assertEqual(proc.returncode, 0, proc.stdout + proc.stderr)
            data = json.loads(out.read_text())
            statuses = {c["name"]: c["status"] for c in data["components"]}
            self.assertEqual(statuses["tls-endpoint"], "fail")
            # spire-server was unknown from image check; not_observed is not worse than unknown
            self.assertEqual(statuses["spire-server"], "unknown")
            # ztactl stays pass (runtime pass does not worsen)
            self.assertEqual(statuses["ztactl"], "pass")
            tls_checks = [c for c in data["checks"] if c.get("component") == "tls-endpoint"]
            self.assertEqual(len(tls_checks), 1)
            self.assertEqual(tls_checks[0]["status"], "fail")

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
            self.assertEqual(status, "fail")
            self.assertGreater(data["summary"]["fail"], 0)

    def test_synthetic_observability_check_does_not_downgrade_owned_component(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            build, inv = self._write_base(td)
            runtime = td / "runtime.json"
            runtime.write_text(json.dumps({
                "schemaVersion": 1,
                "checks": [
                    {"id": "classification-labeler.runtime.tls-observability", "component": "operator-tls-observability", "level": "L2", "expected": "explicit TLS endpoint observation", "observed": "no custom TLS endpoint in operator entrypoint", "status": "not_observed", "reason": "Operator exposes no custom TLS server; cluster-level TLS probes are authoritative"},
                    {"id": "ztactl.runtime.tls-observability", "component": "operator-tls-observability", "level": "L2", "expected": "explicit TLS endpoint observation", "observed": "no custom TLS endpoint in operator entrypoint", "status": "not_observed", "reason": "Operator exposes no custom TLS server; cluster-level TLS probes are authoritative"},
                ],
            }))
            out = td / "evidence.json"
            proc = subprocess.run([
                "python3", str(SCRIPT),
                "--build-report", str(build),
                "--image-inventory", str(inv),
                "--runtime-report", str(runtime),
                "--output", str(out),
            ], capture_output=True, text=True)
            self.assertEqual(proc.returncode, 0, proc.stdout + proc.stderr)
            data = json.loads(out.read_text())
            statuses = {c["name"]: c["status"] for c in data["components"]}
            self.assertEqual(statuses["ztactl"], "pass")
            self.assertEqual(statuses["operator-tls-observability"], "not_observed")
            self.assertEqual(len([c for c in data["checks"] if c["id"].endswith(".runtime.tls-observability")]), 2)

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

    def _run_report(self, td: Path, build: Path, inv: Path) -> dict:
        out = td / "evidence.json"
        proc = subprocess.run(["python3", str(SCRIPT), "--build-report", str(build),
                               "--image-inventory", str(inv), "--output", str(out)],
                              capture_output=True, text=True)
        self.assertEqual(proc.returncode, 0, proc.stdout + proc.stderr)
        return json.loads(out.read_text())

    def test_upstream_provenance_is_unknown_when_absent(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            build, inv = self._write_base(td)
            inv_data = json.loads(inv.read_text())
            next(i for i in inv_data["images"] if i["component"] == "spire-server")["provenance"] = {
                "vendor": None, "imageDigest": None, "attestationRef": None, "verification": "unverified",
            }
            inv.write_text(json.dumps(inv_data))
            data = self._run_report(td, build, inv)
            checks = {c["id"]: c for c in data["checks"]}
            self.assertEqual(checks["spire-server.provenance"]["status"], "unknown")
            self.assertEqual(checks["spire-server.fips-capability"]["status"], "unknown")
            status = next(c for c in data["components"] if c["name"] == "spire-server")["status"]
            self.assertEqual(status, "unknown")

    def test_complete_provenance_does_not_upgrade_capability(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            build, inv = self._write_base(td)
            inv_data = json.loads(inv.read_text())
            inv_data["images"].append({
                "component": "gatekeeper",
                "type": "upstream",
                "repository": "ghcr.io/gatekeeper/gatekeeper",
                "tag": "3.19.0",
                "provenance": {
                    "vendor": "Vendor",
                    "imageDigest": "sha256:" + "a" * 64,
                    "attestationRef": "https://example.invalid/attestation",
                    "verification": "vendor-attested",
                },
            })
            inv.write_text(json.dumps(inv_data))
            data = self._run_report(td, build, inv)
            checks = {c["id"]: c for c in data["checks"]}
            self.assertEqual(checks["gatekeeper.provenance"]["status"], "pass")
            self.assertEqual(checks["gatekeeper.fips-capability"]["status"], "unknown")
            status = next(c for c in data["components"] if c["name"] == "gatekeeper")["status"]
            self.assertEqual(status, "unknown")

    def test_cilium_encryption_config_checks(self):
        cases = [
            ({"enabled": True, "type": "wireguard", "nodeEncryption": True}, "pass"),
            ({"enabled": True, "type": "not-a-cipher", "nodeEncryption": True}, "fail"),
            (None, "unknown"),
        ]
        for facts, expected_status in cases:
            with self.subTest(facts=facts):
                with tempfile.TemporaryDirectory() as td:
                    td = Path(td)
                    build, inv = self._write_base(td)
                    inv_data = json.loads(inv.read_text())
                    cilium = {
                        "component": "cilium",
                        "type": "upstream",
                        "repository": "quay.io/cilium/cilium",
                        "tag": "v1.17.0",
                    }
                    if facts is not None:
                        cilium["config"] = {"encryption": facts}
                    inv_data["images"].append(cilium)
                    inv.write_text(json.dumps(inv_data))
                    data = self._run_report(td, build, inv)
                    check = next(c for c in data["checks"] if c["id"] == "cilium.config.encryption")
                    self.assertEqual(check["status"], expected_status)

    def test_rejected_provenance_fails(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            build, inv = self._write_base(td)
            inv_data = json.loads(inv.read_text())
            inv_data["images"].append({
                "component": "gatekeeper",
                "type": "upstream",
                "repository": "ghcr.io/gatekeeper/gatekeeper",
                "tag": "3.19.0",
                "provenance": {
                    "vendor": "Vendor",
                    "imageDigest": "sha256:" + "a" * 64,
                    "attestationRef": "https://example.invalid/attestation",
                    "verification": "rejected",
                },
            })
            inv.write_text(json.dumps(inv_data))
            data = self._run_report(td, build, inv)
            checks = {c["id"]: c for c in data["checks"]}
            self.assertEqual(checks["gatekeeper.provenance"]["status"], "fail")
            status = next(c for c in data["components"] if c["name"] == "gatekeeper")["status"]
            self.assertEqual(status, "fail")


if __name__ == "__main__":
    unittest.main()
