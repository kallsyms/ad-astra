import json
from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from package_component_graph import proximity_device


class ProximityDeviceTests(unittest.TestCase):
    def winter_source(self):
        root = Path(__file__).resolve().parents[2]
        fixture = json.loads((root / "captures/ps3/analysis/20261009-winter-door/"
                              "winters-run-arena-door-proximity-contract.json").read_text())
        span = next(row for row in fixture["raw_source_spans"]
                    if row["resource"] == "8100d2af" and row["offset"] == 260)
        blob = bytearray(span["offset"] + span["size"])
        struct.pack_into(">I", blob, 256, 0x80802324)
        blob[260:] = bytes.fromhex(span["hex"])
        return blob

    def test_native_fixture_keeps_hold_distinct_from_radius_and_position_offset(self):
        result = proximity_device(self.winter_source(), 260)
        self.assertTrue(result["enabled"])
        self.assertEqual(result["authored_hold_value"], 2.0)
        self.assertEqual(result["query_radius"], 3.0)
        self.assertIsNone(result["optional_query_volume_offset"])
        position, = result["position_records"]
        self.assertAlmostEqual(position["offset_like"][0], -4.0198717, places=6)
        self.assertAlmostEqual(position["offset_like"][2], 1.4382288, places=6)

    def test_disabled_is_preserved_and_bad_dimensions_are_refused(self):
        blob = self.winter_source()
        blob[380] = 0
        self.assertFalse(proximity_device(blob, 260)["enabled"])
        for radius in (-1.0, float("nan")):
            with self.subTest(radius=radius):
                struct.pack_into(">f", blob, 388, radius)
                with self.assertRaises(ValueError):
                    proximity_device(blob, 260)


if __name__ == "__main__":
    unittest.main()
