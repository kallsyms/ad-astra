import math
import sys
import unittest
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_mission_aim import aim_angles


class MissionAimTests(unittest.TestCase):
    def test_foot_origin_uses_camera_height_and_downward_positive_pitch(self):
        yaw, pitch = aim_angles([0, 0, 1.65], [10, 0, 0], 1)
        self.assertAlmostEqual(yaw, 0)
        self.assertAlmostEqual(pitch, math.atan2(.65, 10))
        yaw, pitch = aim_angles([0, 0, 1.65], [0, 10, 5], 1)
        self.assertAlmostEqual(yaw, math.pi/2)
        self.assertLess(pitch, 0)

    def test_rejects_stale_or_degenerate_targets(self):
        for target in ([0, 0, 0], [100, 0, 0], [float('nan'), 0, 0], [0, 0, 10]):
            with self.subTest(target=target), self.assertRaises(ValueError):
                aim_angles([0, 0, 0], target, 0)


if __name__ == '__main__':
    unittest.main()
