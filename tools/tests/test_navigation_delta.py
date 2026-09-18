import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_visual_drive import navigation_delta


class NavigationDeltaTest(unittest.TestCase):
    def test_wall_attempts_and_turns_are_observations_not_progress(self):
        pose = {'uuid': 'same-game', 'position': [1, 2, 3]}
        walk = {'kind': 'stick', 'control': 'left', 'x': 0, 'y': -1, 'seconds': 2}
        turn = {'kind': 'face', 'control': 'right', 'x': -1, 'y': 0, 'seconds': 4}
        feedback, stalled = navigation_delta(pose, pose, [walk], 0)
        self.assertTrue(feedback['low_displacement_after_movement'])
        self.assertEqual(stalled, 1)
        feedback, stalled = navigation_delta(pose, pose, [turn], stalled)
        self.assertFalse(feedback['low_displacement_after_movement'])
        self.assertEqual(stalled, 1)  # A turn neither advances nor clears movement history.
        feedback, stalled = navigation_delta(pose, pose, [walk], stalled)
        self.assertEqual(stalled, 2)
        moved = dict(pose, position=[1, 5, 3])
        feedback, stalled = navigation_delta(pose, moved, [walk], stalled)
        self.assertEqual(feedback['delta_xyz'], [0, 3, 0])
        self.assertEqual(stalled, 0)

    def test_missing_or_changed_telemetry_does_not_carry_stalls(self):
        pose = {'uuid': 'same-game', 'position': [1, 2, 3]}
        for other in ({}, dict(pose, uuid='other'), dict(pose, position=[float('nan'), 0, 0])):
            self.assertEqual(navigation_delta(pose, other, [], 3), (None, 0))
        self.assertEqual(navigation_delta(None, pose, [], 3), (None, 0))


if __name__ == '__main__':
    unittest.main()
