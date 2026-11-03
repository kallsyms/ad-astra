"""Exercise the actual successor CLI with the retained opaque-output harness."""
import copy
import time
from unittest.mock import patch

import call_scalar002 as caller
import test_call_scalar001 as legacy


class Pipeline(legacy.Pipeline):
    def append(self, path, row):
        if path == self.samples and row.get("status") == "sample":
            row = copy.deepcopy(row)
            gate = self.mode != "false_gate"
            if self.mode == "gate_lost_after_control" and len(self.seen) >= 2:
                gate = False
            word = 0x3F800000 if self.value else 0
            if self.mode == "wrong_incoming_baseline":
                word = 0x3F800000
            end = time.time() - (1 if self.mode == "stale_dispatch" else 0)
            row["incoming"] = dict(read_end_unix=end,
                                   value=dict(dispatch_gate=gate, vector_words=[word, 0, 0, 0],
                                              route_update_marker=0 if self.mode == "zero_marker" else 7,
                                              applied_route_marker=6 if self.mode == "unapplied_marker" else 7))
        return super().append(path, row)


class CallerTests(legacy.CallerTests):
    def run_main(self, mode):
        with patch.object(legacy, "caller", caller), patch.object(legacy, "Pipeline", Pipeline):
            return super().run_main(mode)

    def test_false_gate_wrong_buffer_or_stale_dispatch_refuses_before_capture(self):
        for mode in ("false_gate", "wrong_incoming_baseline", "stale_dispatch", "zero_marker", "unapplied_marker"):
            with self.subTest(mode=mode):
                code, result, seen = self.run_main(mode)
                self.assertEqual(code, 1)
                self.assertEqual(seen, [])
                self.assertFalse(result["treatment_whole_write"])
                self.assertFalse(result["restoration_attempted"])
                self.assertTrue(result["sampler_closed"])

    def test_gate_lost_after_control_does_not_send_one(self):
        code, result, seen = self.run_main("gate_lost_after_control")
        self.assertEqual(code, 1)
        self.assertEqual([row["label"] for row in result["actual_writes"]], ["control"])
        self.assertEqual(len(seen), 2)
        self.assertFalse(result["treatment_whole_write"])


if __name__ == "__main__":
    import unittest
    unittest.main()
