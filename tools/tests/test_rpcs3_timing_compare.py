import math
import unittest
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from rpcs3_timing_compare import summarize


class TimingComparisonTests(unittest.TestCase):
    def fixture(self):
        return {
            "hold": 2,
            "samples": [
                {"at": n / 10, "present_label": (((65530 + n * 6) & 65535) << 16) | (n % 3),
                 "ticks": 500 + n * 3}
                for n in range(11)
            ],
            "frames": [{"begin": 0, "end": 0.02}, {"begin": 0.2, "end": 0.23}],
            "failures": [], "identity": {"patch_words": {}}, "inputs": [],
        }

    def test_render_sequence_wrap_is_independent_of_simulation_ticks(self):
        result = summarize(self.fixture())
        self.assertEqual(result["completed_buffers_per_second"], 60)
        self.assertEqual(result["ticks_per_second"], 30)
        self.assertAlmostEqual(result["max_sample_gap"], 0.1)
        self.assertAlmostEqual(result["max_capture_seconds"], 0.03)

    def test_camera_yaw_wrap_does_not_become_a_full_revolution(self):
        trial = self.fixture()
        for index, sample in enumerate(trial["samples"]):
            angle = math.pi - 0.05 + index * 0.01
            sample["look_angles"] = [math.remainder(angle, 2 * math.pi), 0]
        self.assertAlmostEqual(summarize(trial)["input_yaw_travel_radians"], 0.1)

    def test_skipped_buffers_do_not_count_as_observed_flips(self):
        trial = self.fixture()
        for index, sample in enumerate(trial["samples"]):
            sample["flip_timebase"] = index // 2
            sample["skipped_buffers"] = 100 + index
        report = summarize(trial)
        self.assertEqual(report["completed_buffers_per_second"], 60)
        self.assertEqual(report["observed_flip_requests_per_second"], 5)
        self.assertEqual(report["skipped_buffers_per_second"], 10)


if __name__ == "__main__":
    unittest.main()
