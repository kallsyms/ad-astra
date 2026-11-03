"""Check current target readiness and unchanged floor/owner guards offline."""
from copy import deepcopy
import os
import unittest
from unittest.mock import Mock, patch

import aim_fire013 as aim


def observation(position=(-610.2503, 787.8416, -1132.8381)):
    return dict(actor=dict(position=list(aim.FIRING_FLOOR), angles_address=100,
                           camera=dict(camera_mode=4, position=[-645.44, 782.34, -1141.22])),
                target=dict(owner=99, unit_handle=100, definition=0x8108e476, entity=1000, unit=2000), position=list(position))


class AtomicWindowCases(unittest.TestCase):
    def test_current_quiet_position_does_not_require_old_patrol_rectangle(self):
        self.assertTrue(aim.in_lane([-610.2503051757812, 787.8416137695312, -1132.838134765625]))
        self.assertFalse(aim.in_lane([float("nan"), 787, -1133]))
        self.assertFalse(aim.in_lane(aim.FIRING_FLOOR))

    def test_fresh_owner_is_reread_before_return(self):
        first = observation([-610.2503, 787.8416, -1132.8381])
        fresh = observation([-610.2503, 787.8416, -1132.8381])
        observe = Mock(side_effect=[first, fresh])
        self.assertEqual(aim.wait_for_window(observe, 2, Mock()), fresh)
        self.assertEqual(observe.call_count, 2)

    def test_drift_after_candidate_refuses_without_any_fire(self):
        drifted = observation()
        drifted["actor"]["position"] = [-668.2642822265625, 767.9942016601562, -1143.25732421875]
        client = Mock()
        with patch.object(aim.subprocess, "Popen") as popen, \
                patch.object(aim.subprocess, "run") as clear, \
                self.assertRaisesRegex(RuntimeError, "drifted"):
            aim.fire_when_ready(Mock(side_effect=[observation(), drifted]), 12, 22, Mock(), "control", client)
        popen.assert_not_called()
        client.write_many.assert_not_called()
        self.assertEqual(clear.call_args.args[0], ["python3", "control", "pad", "clear", "--all"])

    def test_lane_timeout_never_fires(self):
        outside = observation([-656.7662963867188, 797.2316284179688, -1134.5067138671875])
        with patch.object(aim.time, "monotonic", return_value=2), \
                self.assertRaisesRegex(RuntimeError, "within bound"):
            aim.wait_for_window(Mock(return_value=outside), 2, Mock())

    def test_fresh_window_writes_aim_then_starts_only_one_sequence(self):
        events = []
        child = Mock()
        child.poll.return_value = 0
        child.returncode = 0
        child.communicate.return_value = (b"ordinary stdout", b"")
        client = Mock()
        client.write_many.side_effect = lambda writes: events.append("aim")
        def spawn(*args, **kwargs):
            events.append("fire")
            return child
        with patch.dict(os.environ, D1_CROTA_GUARDIAN="123"), \
                patch.object(aim.subprocess, "Popen", side_effect=spawn) as popen, \
                patch.object(aim.subprocess, "run"):
            aim.fire_when_ready(Mock(return_value=observation()), 12, 22, Mock(), "control", client)
        self.assertEqual(events, ["aim", "fire"])
        popen.assert_called_once()

    def test_drift_during_fire_stops_sequence_before_controller_release(self):
        drifted = deepcopy(observation())
        drifted["actor"]["position"][0] += 1
        child = Mock()
        child.poll.return_value = None
        order = []
        child.terminate.side_effect = lambda: order.append("terminate")
        with patch.dict(os.environ, D1_CROTA_GUARDIAN="123"), \
                patch.object(aim.subprocess, "Popen", return_value=child), \
                patch.object(aim.subprocess, "run", side_effect=lambda *a, **k: order.append("clear")), \
                patch.object(aim.time, "sleep"), self.assertRaisesRegex(RuntimeError, "drifted"):
            aim.fire_when_ready(Mock(side_effect=[observation(), observation(), drifted]), 12, 22,
                                Mock(), "control", Mock())
        self.assertEqual(order, ["terminate", "clear"])

    def test_target_moving_behind_pillar_stops_live_fire_before_release(self):
        outside = observation([-656.7662963867188, 797.2316284179688, -1134.5067138671875])
        child = Mock()
        child.poll.return_value = None
        order = []
        child.terminate.side_effect = lambda: order.append("terminate")
        with patch.dict(os.environ, D1_CROTA_GUARDIAN="123"), \
                patch.object(aim.subprocess, "Popen", return_value=child), \
                patch.object(aim.subprocess, "run", side_effect=lambda *a, **k: order.append("clear")), \
                patch.object(aim.time, "sleep"), self.assertRaisesRegex(RuntimeError, "left current clear"):
            aim.fire_when_ready(Mock(side_effect=[observation(), observation(), outside]), 12, 22,
                                Mock(), "control", Mock())
        self.assertEqual(order, ["terminate", "clear"])


if __name__ == "__main__":
    unittest.main()
