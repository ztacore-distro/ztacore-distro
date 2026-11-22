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


if __name__ == "__main__":
    unittest.main()
