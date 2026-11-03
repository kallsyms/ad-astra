from copy import deepcopy
import sys
import unittest
from unittest.mock import patch
import fire_sequence002 as sequence


def weapon_state(active):
    return dict(active_slot=active, weapons=[dict(slot=0, definition="80a6a09d", loaded=72, reserve=643),
        dict(slot=1, definition="80a6a0d7", loaded=3, reserve=13),
        dict(slot=2, definition="80a6a099", loaded=49, reserve=38)])


class SequenceCases(unittest.TestCase):
    def test_changed_weapon_after_switch_prevents_primary_fire_and_releases_pad(self):
        changed = weapon_state(0)
        changed["weapons"][0]["definition"] = "foreign"
        with patch.object(sequence, "snapshot", side_effect=[weapon_state(2), changed]), \
                patch.object(sequence, "pad") as pad, \
                patch.object(sys, "argv", ["sequence", "pad", "press", "l1", "r1", "--duration", "13.0"]), \
                self.assertRaisesRegex(RuntimeError, "bindings changed"):
            sequence.main()
        self.assertEqual(pad.call_args_list[-1].args, ("clear", "--all"))
        self.assertNotIn(("press", "l1", "r1", "--duration", "4"), [call.args for call in pad.call_args_list])

    def test_stalled_switch_has_fixed_bound_and_releases_pad(self):
        with patch.object(sequence, "snapshot", return_value=weapon_state(2)), \
                patch.object(sequence, "pad") as pad, \
                patch.object(sequence.time, "monotonic", side_effect=[1, 1, 2.1]), \
                patch.object(sequence.time, "sleep"), \
                patch.object(sys, "argv", ["sequence", "pad", "press", "l1", "r1", "--duration", "13.0"]), \
                self.assertRaisesRegex(RuntimeError, "did not settle"):
            sequence.main()
        self.assertEqual(pad.call_args_list[-1].args, ("clear", "--all"))
        self.assertNotIn(("press", "l1", "r1", "--duration", "4"), [call.args for call in pad.call_args_list])


if __name__ == "__main__":
    unittest.main()
