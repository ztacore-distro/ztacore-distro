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


if __name__ == "__main__":
    unittest.main()
