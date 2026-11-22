import json
import subprocess
import tempfile
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "fips-evidence-report.py"


class FipsEvidenceReportTest(unittest.TestCase):
    def test_generates_report_with_disclaimer_and_statuses(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            build = td / "build.json"
            inv = td / "inventory.json"
            out = td / "evidence.json"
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


if __name__ == "__main__":
    unittest.main()