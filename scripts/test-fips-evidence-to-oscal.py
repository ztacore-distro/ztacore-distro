import json
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = ROOT / "scripts" / "fips-evidence-to-oscal.py"


class FipsEvidenceToOscalTest(unittest.TestCase):
    def test_converts_evidence_with_disclaimer_and_components(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            src = td / "evidence.json"
            out = td / "oscal.json"
            src.write_text(json.dumps({
                "schemaVersion": 1,
                "gitSha": "abc123",
                "profile": "fips",
                "chartVersion": "0.1.8-gtm",
                "disclaimer": "This report records build, deployment, and runtime observations. It does not constitute FIPS 140-3 certification of the complete system.",
                "components": [
                    {"name": "ztactl", "status": "pass", "claimLevel": "L1", "type": "owned", "image": {"repository": "ghcr.io/x/ztactl", "tag": "fips", "digest": "sha256:aaa"}},
                    {"name": "tls-endpoint", "status": "not_observed", "claimLevel": "L2", "type": "runtime-probe"},
                ],
                "checks": [
                    {"id": "ztactl.build.gofips140", "component": "ztactl", "level": "L0", "status": "pass", "observed": "v1.26.0"},
                    {"id": "tls.127.0.0.1.443", "component": "tls-endpoint", "level": "L2", "status": "not_observed", "observed": ""},
                ],
                "summary": {"pass": 1, "fail": 0, "unknown": 0, "not_observed": 1, "not_applicable": 0},
            }))
            p = subprocess.run(["python3", str(SCRIPT), "--input", str(src), "--output", str(out)], capture_output=True, text=True)
            self.assertEqual(p.returncode, 0, p.stdout + p.stderr)
            d = json.loads(out.read_text())
            self.assertIn("component-definition", d)
            cd = d["component-definition"]
            self.assertEqual(cd["metadata"]["oscal-version"], "1.1.3")
            props = cd["metadata"]["props"]
            self.assertTrue(any(pr.get("name") == "fips-evidence-disclaimer" for pr in props))
            self.assertTrue(any(pr.get("name") == "summary:not_observed" and pr.get("value") == "1" for pr in props))
            comps = {c["title"]: c for c in cd["components"]}
            self.assertEqual(comps["ztactl"]["props"][0]["name"], "fips-status")
            z_props = {p["name"]: p["value"] for p in comps["ztactl"]["props"]}
            self.assertEqual(z_props["fips-status"], "pass")
            self.assertEqual(z_props["check:ztactl.build.gofips140:status"], "pass")
            t_props = {p["name"]: p["value"] for p in comps["tls-endpoint"]["props"]}
            self.assertEqual(t_props["fips-status"], "not_observed")


if __name__ == "__main__":
    unittest.main()
