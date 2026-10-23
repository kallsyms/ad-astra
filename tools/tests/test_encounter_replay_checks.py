import copy
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import encounter_replay_checks as checks


class ReplayChecksTests(unittest.TestCase):
    def test_controls_preserve_payload_and_declared_packet_collateral(self):
        request = dict(origin_us=1000, inputs=[dict(id="a", frame=1, time_us=1000, schema_hex="beef"),
                                             dict(id="b", frame=2, time_us=2000, schema_hex="cafe")])
        history = dict(changes=[dict(frame_order=2, record=dict(sensor=dict(key=0x12, variant=1, index=3)))])
        variants, provenance = checks.prepare(request, history, "00000012:1:3")
        self.assertEqual(variants["withheld"]["inputs"], request["inputs"][:1])
        self.assertEqual(provenance["removed_packet_ids"], ["b"])
        self.assertEqual([row["schema_hex"] for row in variants["duplicate"]["inputs"]],
                         ["beef", "beef", "cafe", "cafe"])
        self.assertEqual(variants["clock-shift"]["inputs"][1]["time_us"] - variants["clock-shift"]["origin_us"], 1000)
        self.assertEqual(request["origin_us"], 1000)

    def test_no_feedback_is_checked_against_retail_not_candidate_initialization(self):
        request = dict(origin_us=1000, cutoff=dict(phase="wave"))
        reference = dict(timeline=[dict(key="wave", name="wave", family=1, time_us=1000,
                                        state=dict(counts=[1]), observation="authority_change")])

        def result(at):
            return dict(observations=[dict(key="boss", name="boss", family=1, time_us=at,
                                          state=dict(DesiredMemberCounts=[1], Generation=1))],
                        commands=[], final_state=dict(phase="wave"))

        baseline = result(1000)
        variants = {name: copy.deepcopy(baseline) for name in ["baseline", "duplicate", "no-feedback", "withheld", "reopen"]}
        variants["clock-shift"] = result(1000 + checks.SHIFT_US)
        report = checks.assess(request, reference, variants, ["boss"])
        by_id = {row["id"]: row for row in report["checks"]}
        self.assertTrue(by_id["duplicate_packets"]["passed"])
        self.assertTrue(by_id["durable_vm_reopen"]["passed"])
        self.assertTrue(by_id["absolute_clock_shift"]["passed"])
        self.assertFalse(by_id["no_feedback"]["passed"])
        self.assertFalse(by_id["withheld_prerequisite"]["passed"])


if __name__ == "__main__":
    unittest.main()
