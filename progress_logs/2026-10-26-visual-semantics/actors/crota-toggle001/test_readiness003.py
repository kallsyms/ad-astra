from copy import deepcopy
import unittest
from unittest.mock import Mock, patch

import wait_firing_readiness003 as ready


def row(position):
    return dict(actor=dict(position=list(ready.FIRING_FLOOR)), target=dict(owner=99, unit_handle=100, definition=0x8108e476, entity=1000, unit=2000), position=position)


class ReadinessCases(unittest.TestCase):
    def test_late_wrong_lane_then_early_forward_entry(self):
        outside = row([-656.75, 797.21, -1134.5])
        first = row([-628.0, 761.8, -1134.65])
        next_row = row([-627.5, 762.3, -1134.65])
        source = Mock(side_effect=[outside, first, next_row, next_row])
        records = Mock()
        with patch.object(ready.time, "monotonic", return_value=1), patch.object(ready.time, "sleep"):
            ready.wait_ready(source, 90, records)
        self.assertEqual(source.call_count, 4)
        self.assertEqual(records.call_args.args[0]["status"], "ready")

    def test_reverse_leg_does_not_qualify(self):
        source = Mock(side_effect=[row([-627.0, 762.8, -1134.65]), row([-627.5, 762.3, -1134.65])])
        with patch.object(ready.time, "monotonic", side_effect=[0, 0, 90]), \
                patch.object(ready.time, "sleep"), self.assertRaisesRegex(RuntimeError, "within readiness bound"):
            ready.wait_ready(source, 90, Mock())

    def test_floor_drift_refuses_immediately(self):
        drifted = row([-627.0, 762.8, -1134.65])
        drifted["actor"]["position"][0] += .01
        source = Mock(return_value=drifted)
        with self.assertRaisesRegex(RuntimeError, "drifted"):
            ready.wait_ready(source, 90, Mock())
        source.assert_called_once()

    def test_target_replacement_refuses(self):
        first = row([-628.0, 761.8, -1134.65])
        replaced = deepcopy(first)
        replaced["target"]["owner"] = 100
        with patch.object(ready.time, "sleep"), self.assertRaisesRegex(RuntimeError, "allocation changed"):
            ready.wait_ready(Mock(side_effect=[first, replaced]), 90, Mock())


if __name__ == "__main__":
    unittest.main()
