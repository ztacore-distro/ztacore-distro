import json
import subprocess
import tempfile
import unittest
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

    def test_fips_overlay_pins_spire_ca_key_type(self):
        overlay = ROOT / "charts" / "ztacore" / "values-fips.yaml"
        with tempfile.TemporaryDirectory() as td:
            out = Path(td) / "inventory.json"
            p = subprocess.run(["python3", str(SCRIPT), "--values", str(overlay), "--output", str(out)],
                               capture_output=True, text=True)
            self.assertEqual(p.returncode, 0, p.stdout + p.stderr)
            spire = next(i for i in json.loads(out.read_text())["images"]
                         if i["component"] == "spire-server")
            self.assertEqual(spire["config"]["caKeyType"], "EC_P384")

    def test_cilium_encryption_facts_are_emitted(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            values = td / "values.yaml"
            values.write_text('cilium:\n  encryption:\n    enabled: true\n    type: "wireguard"\n    nodeEncryption: true\n')
            provenance = td / "provenance.json"
            provenance.write_text(json.dumps({"schemaVersion": 1, "components": {}}))
            out = td / "inventory.json"
            p = subprocess.run([
                "python3", str(SCRIPT), "--values", str(values),
                "--config-values", str(values), "--provenance", str(provenance),
                "--output", str(out),
            ], capture_output=True, text=True)
            self.assertEqual(p.returncode, 0, p.stdout + p.stderr)
            images = json.loads(out.read_text())["images"]
            cilium = next(i for i in images if i["component"] == "cilium")
            self.assertEqual(cilium["config"], {
                "encryption": {"enabled": True, "type": "wireguard", "nodeEncryption": True},
            })

    def test_all_upstream_components_are_always_emitted(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            values = td / "values.yaml"
            values.write_text('spire:\n  enabled: true\n')
            provenance = td / "provenance.json"
            provenance.write_text(json.dumps({"schemaVersion": 1, "components": {}}))
            out = td / "inventory.json"
            p = subprocess.run([
                "python3", str(SCRIPT), "--values", str(values),
                "--config-values", str(values), "--provenance", str(provenance),
                "--output", str(out),
            ], capture_output=True, text=True)
            self.assertEqual(p.returncode, 0, p.stdout + p.stderr)
            images = json.loads(out.read_text())["images"]
            components = {i["component"] for i in images}
            self.assertTrue({"spire-server", "spire-agent", "gatekeeper", "cilium", "cedar"} <= components)
            for image in images:
                if image["component"] in {"spire-server", "spire-agent", "gatekeeper", "cilium", "cedar"}:
                    self.assertIsInstance(image["provenance"], dict)

    def test_provenance_is_copied_into_inventory(self):
        with tempfile.TemporaryDirectory() as td:
            td = Path(td)
            values = td / "values.yaml"
            values.write_text('spire:\n  enabled: true\n')
            provenance = td / "provenance.json"
            provenance.write_text(json.dumps({
                "schemaVersion": 1,
                "components": {"cilium": {"vendor": "Example Vendor"}},
            }))
            out = td / "inventory.json"
            p = subprocess.run([
                "python3", str(SCRIPT), "--values", str(values),
                "--config-values", str(values), "--provenance", str(provenance),
                "--output", str(out),
            ], capture_output=True, text=True)
            self.assertEqual(p.returncode, 0, p.stdout + p.stderr)
            images = json.loads(out.read_text())["images"]
            cilium = next(i for i in images if i["component"] == "cilium")
            self.assertEqual(cilium["provenance"]["vendor"], "Example Vendor")


if __name__ == "__main__":
    unittest.main()
