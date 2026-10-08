import math
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from package_map_approaches import approaches, sensor_candidates


class ApproachTests(unittest.TestCase):
    def graph(self):
        # A trigger bottom is not a floor: deliberately tall and asymmetric.
        volume = dict(key="12345678:58:4", minimum=[10, 20, -50], maximum=[14, 30, 60],
                      transform=dict(quaternion=[0, 0, 0, 1], position=[0, 0, 0], scale=1))
        return dict(controllers=[dict(key="12345678", variant=29, index=3, name="entry",
                                      config_tag="80000001", scopes=[dict(map_bubble=4)],
                                      phase_hash="abcdef01", source_resources=[volume["key"]])],
                    definitions={"80000001": dict(sha256="config"),
                                 "80000002": dict(tag="80000002", sha256="geometry", volumes=[volume])})

    def test_candidates_face_anchor(self):
        for candidate in approaches([7, -4, 10], 2, 0.5):
            x, y, z = candidate["position"]
            self.assertAlmostEqual(math.hypot(x - 7, y + 4), 2)
            self.assertAlmostEqual(x + 2 * math.cos(candidate["heading"]), 7)
            self.assertAlmostEqual(y + 2 * math.sin(candidate["heading"]), -4)
            self.assertEqual(z, 10.5)

    def test_trigger_approaches_stay_outside_and_require_independent_z(self):
        row, = sensor_candidates(self.graph(), "12345678:29:3")
        self.assertEqual(row["z_interval"], [-50, 60])
        self.assertTrue(row["z_requires_floor_evidence"])
        self.assertFalse(row["floor_verified"])
        for candidate in row["approaches_xy"]:
            x, y = candidate["position_xy"]
            self.assertTrue(x < 10 or x > 14 or y < 20 or y > 30)
            self.assertNotIn("position", candidate)

    def test_transformed_or_missing_geometry_is_not_a_landing(self):
        graph = self.graph()
        graph["definitions"]["80000002"]["volumes"][0]["transform"]["position"] = [100, 0, 0]
        row, = sensor_candidates(graph, "12345678:29:3")
        self.assertEqual(row["unresolved"], "nonidentity_volume_transform")
        self.assertNotIn("approaches_xy", row)
        del graph["definitions"]["80000002"]
        row, = sensor_candidates(graph, "12345678:29:3")
        self.assertEqual(row["unresolved"], "source_geometry_not_decoded")
        with self.assertRaises(ValueError):
            sensor_candidates(graph, "87654321:29:3")


if __name__ == "__main__":
    unittest.main()
