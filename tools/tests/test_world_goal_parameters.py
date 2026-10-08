import json
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from decode_world_goal_parameters import decode_control_packet, decode_reliable_message, survey_jsonl


class WorldGoalParametersTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.fixtures = json.loads((Path(__file__).parent / "fixtures/world_goal_parameters.json").read_text())

    def decode(self, name):
        return decode_control_packet(bytes.fromhex(self.fixtures[name]))

    def test_resume_and_restart_keep_distinct_checkpoint_intent(self):
        resume = self.decode("resume_request")[0]
        restart = self.decode("restart_update")[0]
        self.assertEqual(resume["members"][5]["descriptor"]["checkpoint_ordinal"], 5)
        self.assertEqual(restart["members"][5]["descriptor"]["checkpoint_ordinal"], -1)
        self.assertEqual(resume["members"][5]["optional_activity_ids"], [None, 2047])
        self.assertEqual(restart["clear_mask"], 32)
        self.assertTrue(restart["full_snapshot"])
        for packet in (resume, restart):
            self.assertEqual(packet["members"][5]["descriptor"]["resolved_activity_index"], 23)

    def test_unsupported_member_is_not_skipped_to_find_checkpoint_pattern(self):
        with self.assertRaisesRegex(ValueError, "unsupported goal member2"):
            self.decode("unsupported_preceding_member")

    def test_retail_reliable_updates_preserve_activity_and_clear_masks(self):
        decoded = {}
        for sample in self.fixtures["retail_examples"]:
            payload = bytes.fromhex(sample["hex"])
            decoded[sample["frames"][0]] = decode_reliable_message(payload, sample["bits"])
            with self.assertRaisesRegex(ValueError, "extent"):
                decode_reliable_message(payload, sample["bits"] - 1)
        self.assertEqual(decoded["560"]["clear_mask"], 3143924)
        self.assertEqual(set(decoded["560"]["members"]), {0, 1, 3})
        self.assertEqual(decoded["563"]["requested_mask"], 0)
        activity = decoded["582"]["members"][8]["descriptor"]
        self.assertEqual(activity["resolved_activity_index"], 1)
        self.assertEqual(activity["checkpoint_ordinal"], -1)

    def test_invalid_native_bounds_are_rejected(self):
        for name, message in [("invalid_member_count", "capacity"), ("invalid_mask", "out-of-range")]:
            with self.subTest(name=name), self.assertRaisesRegex(ValueError, message):
                self.decode(name)

    def test_truncation_and_extra_data_cannot_be_valid_launches(self):
        body = bytes.fromhex(self.fixtures["resume_request"])
        for length in range(len(body)):
            with self.subTest(length=length), self.assertRaises((ValueError, EOFError)):
                decode_control_packet(body[:length])
        with self.assertRaisesRegex(ValueError, "trailing"):
            decode_control_packet(body + b"\0")

    def test_survey_distinguishes_missing_peer_evidence_from_no_matches(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "trace.jsonl"
            bap_row = {"kind": "bap_frame", "payload_hex": self.fixtures["resume_request"]}
            path.write_text(json.dumps(bap_row) + "\n")
            with self.assertRaisesRegex(ValueError, "no plaintext_hex records"):
                survey_jsonl(path)
            peer_row = {"plaintext_hex": self.fixtures["resume_request"]}
            path.write_text(json.dumps(bap_row) + "\n" + json.dumps(peer_row) + "\n")
            result = survey_jsonl(path)
            self.assertEqual(result["packets"], 1)
            self.assertEqual(result["rows_without_plaintext"], 1)
            desired = result["matches"][0]["messages"][0]["members"][5]
            self.assertEqual(desired["descriptor"]["checkpoint_ordinal"], 5)


if __name__ == "__main__":
    unittest.main()
