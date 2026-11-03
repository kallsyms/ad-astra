from copy import deepcopy
import unittest

from clock_window001 import qualified_clock_window


def row(tick, start, finish, completed):
    return dict(time=completed, native_clock=dict(pointer=100, hz=30, seconds_per_tick_word=0x3D088889,
                                                tick=tick, read_interval_unix=[start, finish]))


class TickReadWindowCases(unittest.TestCase):
    def test_variable_post_read_latency_does_not_change_tick_rate(self):
        first = row(30, 100, 100.01, 100.2)
        second = row(90, 102, 102.01, 105)
        result = qualified_clock_window(first, second)
        self.assertAlmostEqual(result["lower_hz"], 60 / 2.01)
        self.assertAlmostEqual(result["upper_hz"], 60 / 1.99)
        moved = deepcopy(second)
        moved["time"] = 110
        self.assertEqual(qualified_clock_window(first, moved), result)

    def test_midpoint_inside_is_insufficient_when_uncertainty_crosses_bound(self):
        with self.assertRaisesRegex(RuntimeError, "outside"):
            qualified_clock_window(row(0, 100, 100.1, 101), row(40, 102, 102.1, 103))

    def test_overlapping_intervals_refuse_without_division(self):
        with self.assertRaisesRegex(RuntimeError, "nonoverlapping"):
            qualified_clock_window(row(0, 100, 101, 102), row(30, 100.5, 101.5, 103))

    def test_changed_clock_or_nonadvancing_tick_refuses(self):
        a, b = row(30, 100, 100.01, 101), row(90, 102, 102.01, 103)
        b["native_clock"]["pointer"] = 200
        with self.assertRaisesRegex(RuntimeError, "lifetime"):
            qualified_clock_window(a, b)
        b["native_clock"]["pointer"] = 100
        b["native_clock"]["tick"] = 30
        with self.assertRaisesRegex(RuntimeError, "advancing"):
            qualified_clock_window(a, b)


if __name__ == "__main__":
    unittest.main()
