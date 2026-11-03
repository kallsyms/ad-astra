"""Actual exported-identity substage controls; no invented failed-read transcript."""

import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import candidate_content136 as content
import sample_candidate137 as sampler


HERE = Path(__file__).resolve().parent
ROWS = [json.loads(line) for path in sorted((HERE / "actual009").glob("samples-*.jsonl"))
        for line in path.read_text().splitlines() if json.loads(line)["status"] == "sample"]


def captured(row):
    member = row["member_positions"]["targets"][0]
    target = row["selected_member_content"][0]["target"]
    words = [int(member["entity_flags"], 16), member["owner"], target["unit_handle"]]
    header = [target["definition"], target["owner"]]
    return target, words, header


class CapturedIdentityClient:
    """Replay only exported identity words; pool resolution is outside this fixture.

    The table base follows the independently qualified slot formula from the
    captured full owner/entity. This is not a raw ordered PINE journal and does
    not pretend to reproduce the three actual failed tuples.
    """

    def __init__(self, row, final=None, initial_error=None):
        self.target, self.before, self.header = captured(row)
        self.after = final or self.before
        self.entity_reads = 0
        self.initial_error = initial_error

    def read_many(self, operations):
        target = self.target
        if operations == [("read32", 0x01A1D9E8), ("read32", 0x01A1D9EC)]:
            return [target["entity"] - (target["owner"] & 8191) * 0xC0, 0xC0]
        if operations == [("read32", target["entity"] + offset) for offset in (4, 12, 0x3C)]:
            self.entity_reads += 1
            if self.initial_error:
                raise self.initial_error
            return list(self.before if self.entity_reads == 1 else self.after)
        if operations == [("read32", target["unit"] + offset) for offset in (4, 0x3C)]:
            return list(self.header)
        raise AssertionError("Uncaptured read in the declared identity substage: " + repr(operations))


class ContentControls(unittest.TestCase):
    def test_all_29_captured_identities_pass(self):
        for row in ROWS:
            with self.subTest(time=row["start_unix"]):
                client = CapturedIdentityClient(row)
                target = client.target
                with patch.object(content, "resolve_unit_resource", return_value=target["unit"]):
                    actual = content.current_content(client, target["owner"], target["definition"], target["entity"])
                self.assertEqual(actual, target)

    def test_observed_flag_transition_discards_entire_read(self):
        left = next(row for row in ROWS if captured(row)[1][0] == 0x9E020)
        right = next(row for row in ROWS if captured(row)[1][0] == 0x9C020)
        client = CapturedIdentityClient(left, final=captured(right)[1])
        target = client.target
        with patch.object(content, "resolve_unit_resource", return_value=target["unit"]):
            with self.assertRaises(content.CoherenceRace) as raised:
                content.current_content(client, target["owner"], target["definition"], target["entity"])
        self.assertEqual(raised.exception.diagnostic["entity_before"][0], 0x9E020)
        self.assertEqual(raised.exception.diagnostic["entity_after"][0], 0x9C020)

    def test_same_handle_backing_change_discards_without_acceptance(self):
        client = CapturedIdentityClient(ROWS[0])
        target = client.target
        with patch.object(content, "resolve_unit_resource", side_effect=[target["unit"], target["unit"] + 0x40]):
            with self.assertRaises(content.CoherenceRace):
                content.current_content(client, target["owner"], target["definition"], target["entity"])

    def test_generation_owner_and_content_handle_changes_stay_fatal(self):
        for index, mask in [(1, 0x2000), (2, 0x8000000)]:
            with self.subTest(index=index):
                target, words, _ = captured(ROWS[0])
                words[index] ^= mask
                client = CapturedIdentityClient(ROWS[0], final=words)
                with patch.object(content, "resolve_unit_resource", return_value=target["unit"]):
                    with self.assertRaises(content.ContentIdentityError):
                        content.current_content(client, target["owner"], target["definition"], target["entity"])

    def test_undeclared_initial_flags_stay_fatal_with_both_tuples(self):
        client = CapturedIdentityClient(ROWS[0])
        client.before[0] = 0x9E030
        target = client.target
        with self.assertRaises(content.ContentIdentityError) as raised:
            content.current_content(client, target["owner"], target["definition"], target["entity"])
        self.assertEqual(raised.exception.diagnostic["entity_before"], client.before)
        self.assertEqual(raised.exception.diagnostic["entity_after"], client.before)

    def test_definition_drift_stays_fatal(self):
        client = CapturedIdentityClient(ROWS[0])
        target = client.target
        client.header[0] ^= 1
        with patch.object(content, "resolve_unit_resource", return_value=target["unit"]):
            with self.assertRaises(content.ContentIdentityError):
                content.current_content(client, target["owner"], target["definition"], target["entity"])

    def test_unlisted_final_flags_remain_fatal_even_when_backing_moves(self):
        target, words, _ = captured(ROWS[0])
        words[0] = 0x9E030
        client = CapturedIdentityClient(ROWS[0], final=words)
        with patch.object(content, "resolve_unit_resource", side_effect=[target["unit"], target["unit"] + 0x40]):
            with self.assertRaises(content.ContentIdentityError):
                content.current_content(client, target["owner"], target["definition"], target["entity"])

    def test_transport_error_propagates_with_unavailable_reread_explicit(self):
        client = CapturedIdentityClient(ROWS[0], initial_error=OSError("injected PINE transport failure"))
        target = client.target
        with self.assertRaises(OSError) as raised:
            content.current_content(client, target["owner"], target["definition"], target["entity"])
        self.assertIsNone(raised.exception.diagnostic["entity_before"])
        self.assertIsNone(raised.exception.diagnostic["entity_after"])
        self.assertIn("transport failure", raised.exception.diagnostic["after_read_error"])

    def test_outer_bracket_backing_drift_discards_but_identity_drift_refuses(self):
        target, _, _ = captured(ROWS[0])
        moved = dict(target, unit=target["unit"] + 0x40)
        with self.assertRaises(content.CoherenceRace):
            content.require_same_content(target, moved)
        for key in ["owner", "entity", "unit_handle", "definition"]:
            with self.subTest(key=key):
                wrong = dict(moved)
                wrong[key] ^= 1
                with self.assertRaises(content.ContentIdentityError):
                    content.require_same_content(target, wrong)

    def test_sampler_ninth_coherence_miss_stops_and_keeps_diagnostics(self):
        error = content.refused(content.CoherenceRace, "coherence control", {"actual": [1, 2, 3]})
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "samples.jsonl"
            with patch.object(sampler.reader, "sample", side_effect=error):
                with patch.object(sampler.time, "sleep"):
                    with self.assertRaisesRegex(RuntimeError, "miss bound exceeded"):
                        sampler.sample_loop(None, {}, path, 1, {})
            rows = [json.loads(line) for line in path.read_text().splitlines()]
            self.assertEqual(len(rows), 9)
            self.assertTrue(all(row["status"] == "discarded_coherence_bracket" for row in rows))
            self.assertEqual(rows[-1]["diagnostic"], {"actual": [1, 2, 3]})

    def test_sampler_owner_failure_is_not_discarded(self):
        error = content.refused(content.ContentIdentityError, "owner control", {"owner_after": 7})
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "samples.jsonl"
            with patch.object(sampler.reader, "sample", side_effect=error):
                with self.assertRaises(content.ContentIdentityError):
                    sampler.sample_loop(None, {}, path, 1, {})
            row = json.loads(path.read_text())
            self.assertEqual(row["status"], "refused")
            self.assertEqual(row["diagnostic"], {"owner_after": 7})


if __name__ == "__main__":
    unittest.main()
