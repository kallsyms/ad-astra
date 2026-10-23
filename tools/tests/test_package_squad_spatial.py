import json
from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from package_squad_spatial import placement_sources


class SquadSpatialTests(unittest.TestCase):
    def test_spire_points_preserve_distinct_heights_and_unknown_member_selectors(self):
        fixture = json.loads((Path(__file__).parent /
                              "fixtures/spire-squad-points.json").read_text())
        records = bytes.fromhex("".join(fixture["records_hex"]))
        blob = bytearray(84 + len(records))
        struct.pack_into(">I", blob, 0, len(blob))
        struct.pack_into(">2I", blob, 0x24, 4, 68 - 0x28)
        struct.pack_into(">5I", blob, 64, 0x80800184, 4, 0x8080132b, 0, 0)
        blob[84:] = records
        result = placement_sources(blob)
        self.assertEqual(result["regions"], [])
        self.assertEqual(len(result["points"]), 4)
        first, _, lower, _ = result["points"]
        self.assertAlmostEqual(first["position"][0], 56.347988, places=5)
        self.assertAlmostEqual(first["position"][2], 61.894585, places=5)
        self.assertAlmostEqual(lower["position"][2], 56.164223, places=5)
        self.assertEqual([p["unknown_28"] for p in result["points"]],
                         ["00000000", "00000001", "00000002", "00000003"])

    def winter_fixture(self):
        root = Path(__file__).resolve().parents[2]
        contract = json.loads((root / "captures/ps3/analysis/"
                               "20261009-winter-reinforcement-review/"
                               "lower01-authored-placement-contract.json").read_text())
        # Independently recorded native region bytes, embedded in a minimal tag.
        words = contract["source"]["region_fields_hex"]
        record = bytes.fromhex("".join(words[f"{offset:02x}"]
                                       for offset in range(0, 144, 4)))
        blob = bytearray(64 + 20 + len(record))
        struct.pack_into(">I", blob, 0, len(blob))
        struct.pack_into(">2I", blob, 0x2c, 1, 68 - 0x30)
        struct.pack_into(">5I", blob, 64, 0x80800184, 1, 0x80801465, 0, 0)
        blob[84:] = record
        return blob

    def test_native_winter_region_kept_separate_from_local_member_transforms(self):
        result = placement_sources(self.winter_fixture())
        self.assertEqual(result["points"], [])
        region, = result["regions"]
        for actual, expected in zip(region["position"], [-599.848145, 1044.136963, 1.85]):
            self.assertAlmostEqual(actual, expected, places=5)
        self.assertEqual((region["radius"], region["axis"], region["extent"]),
                         (3.0, [0.0, 0.0, 1.0], 2.0))
        self.assertEqual(region["unknown_84"], "811c9dc5")

    def test_refuse_truncated_wrong_schema_and_nonfinite_geometry(self):
        original = self.winter_fixture()
        for mutation in ("truncated", "schema", "nonfinite"):
            with self.subTest(mutation=mutation):
                blob = bytearray(original)
                if mutation == "truncated":
                    del blob[-4:]
                    struct.pack_into(">I", blob, 0, len(blob))
                elif mutation == "schema":
                    struct.pack_into(">I", blob, 72, 0x8080132b)
                else:
                    struct.pack_into(">f", blob, 84, float("nan"))
                with self.assertRaises(ValueError):
                    placement_sources(blob)


if __name__ == "__main__":
    unittest.main()
