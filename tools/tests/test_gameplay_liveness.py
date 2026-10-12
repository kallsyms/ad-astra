import copy
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_gameplay_liveness as controller
import rpcs3_inactivity_probe as probe
from test_inactivity_probe import ReadOnlyClient


class GameplayLivenessTests(unittest.TestCase):
    def setUp(self):
        self.before = probe.inspect(ReadOnlyClient(ready=0), lambda: (123, 456),
                                    input_clocks_only=True)
        self.after = copy.deepcopy(self.before)
        self.after.update(digital_ms=2000, analog_ms=3000, combined_ms=2000)
        self.commands = []
        self.moved = False
        self.replaced = False

    def guard(self):
        if self.replaced:
            raise RuntimeError("guardian incarnation changed")
        return {"position": [1.0 if self.moved else 0.0, 0.0, 0.0]}

    def pad(self, *command):
        self.commands.append(command)
        if command[0] == "stick":
            self.moved = True

    def cycle(self):
        samples = iter((self.before, self.after))
        return controller.input_cycle(self.guard, lambda: next(samples), self.pad, strafe=0.55)

    def test_fallback_clocks_must_all_advance_without_claiming_an_age(self):
        receipt = self.cycle()
        self.assertTrue(receipt["feedback"]["both_categories_observed"])
        self.assertTrue(receipt["feedback"]["combined_advanced"])
        self.assertFalse(receipt["after"]["age_available"])
        self.assertIsNone(receipt["after"]["inactivity_age_ms"])
        self.assertEqual(receipt["distance"], 1)

    def test_button_receipt_and_displacement_do_not_replace_native_feedback(self):
        self.after["digital_ms"] = self.before["digital_ms"]
        with self.assertRaises(controller.CycleRejected) as rejected:
            self.cycle()
        self.assertEqual(rejected.exception.receipt["distance"], 1)
        self.assertFalse(rejected.exception.receipt["feedback"]["digital_advanced"])
        self.assertEqual(len(self.commands), 3)  # No automatic retry.

    def test_category_changes_with_stale_combined_timestamp_are_rejected(self):
        self.after["combined_ms"] = self.before["combined_ms"]
        with self.assertRaises(controller.CycleRejected) as rejected:
            self.cycle()
        self.assertTrue(rejected.exception.receipt["feedback"]["both_categories_observed"])
        self.assertFalse(rejected.exception.receipt["feedback"]["combined_advanced"])

    def test_lifetime_change_between_samples_invalidates_clock_comparison(self):
        self.after["process"] = [123, 457]
        with self.assertRaisesRegex(RuntimeError, "lifetime"):
            self.cycle()

    def test_owner_loss_after_button_stops_before_stick(self):
        def replace_after_button(*command):
            self.pad(*command)
            if command[0] == "press":
                self.replaced = True
        samples = iter((self.before, self.after))
        with self.assertRaisesRegex(RuntimeError, "incarnation"):
            controller.input_cycle(self.guard, lambda: next(samples), replace_after_button, strafe=0.55)
        self.assertEqual([command[0] for command in self.commands], ["clear", "press"])

    def test_unexpected_large_travel_is_rejected_despite_clock_feedback(self):
        def large_move():
            return {"position": [20.0 if self.moved else 0.0, 0.0, 0.0]}
        samples = iter((self.before, self.after))
        with self.assertRaisesRegex(controller.CycleRejected, "strafe envelope"):
            controller.input_cycle(large_move, lambda: next(samples), self.pad, strafe=0.55)

    def test_controller_lock_is_exclusive_until_closed(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            with controller.locked_controller(28012, directory=directory):
                with self.assertRaisesRegex(RuntimeError, "another.*controller"):
                    controller.locked_controller(28012, directory=directory)
            with controller.locked_controller(28012, directory=directory):
                pass

    def test_teardown_clears_original_peer_but_never_replacement(self):
        cleared = []
        controller.clear_owned_pad((123, 456), lambda: None, lambda: (123, 456),
                                   lambda: cleared.append("original"))
        with self.assertRaisesRegex(RuntimeError, "lifetime changed"):
            controller.clear_owned_pad((123, 456), lambda: None, lambda: (123, 457),
                                       lambda: cleared.append("replacement"))
        self.assertEqual(cleared, ["original"])


if __name__ == "__main__":
    unittest.main()
