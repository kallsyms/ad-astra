from copy import deepcopy
import unittest
from unittest.mock import Mock, patch
import fire_sequence004 as sequence
from test_fire_sequence004 import weapon_state


class ReloadCases(unittest.TestCase):
    def states(self):
        full = weapon_state(2)
        pending = deepcopy(full)
        pending["weapons"][2].update(loaded=0, reserve=87)
        return pending, full

    def test_pending_then_full_is_read_only_without_another_reload_input(self):
        pending, full = self.states()
        with patch.object(sequence, "snapshot", side_effect=[pending, pending, full]), \
                patch.object(sequence, "pad") as pad, patch.object(sequence.time, "sleep"):
            self.assertEqual(sequence.wait_loaded({2: 49}, pending), full)
        pad.assert_not_called()

    def test_foreign_equipment_never_becomes_a_reload_predecessor(self):
        pending, full = self.states()
        full["weapons"][2]["definition"] = "foreign"
        with patch.object(sequence, "snapshot", return_value=full) as read, \
                self.assertRaisesRegex(RuntimeError, "bindings changed"):
            sequence.wait_loaded({2: 49}, pending)
        read.assert_called_once()

    def test_pending_timeout_is_bounded_and_has_no_reload_retry(self):
        pending, _ = self.states()
        with patch.object(sequence, "snapshot", return_value=pending), \
                patch.object(sequence.time, "monotonic", side_effect=[0, 0, 8]), \
                patch.object(sequence.time, "sleep"), patch.object(sequence, "pad") as pad, \
                self.assertRaisesRegex(RuntimeError, "within bound"):
            sequence.wait_loaded({2: 49}, pending)
        pad.assert_not_called()


if __name__ == "__main__":
    unittest.main()
