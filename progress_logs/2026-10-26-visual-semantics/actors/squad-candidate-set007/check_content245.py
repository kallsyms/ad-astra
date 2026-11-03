"""Actual exported-identity substage controls; no invented failed-read transcript."""

import copy
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import candidate_content244 as content
import sample_candidate247 as sampler


HERE = Path(__file__).resolve().parent
ACTUAL203 = HERE.parent / "entity-lifetime-flags237/actual203"
ROWS = [json.loads(line) for path in sorted((HERE / "actual009").glob("samples-*.jsonl"))
        for line in path.read_text().splitlines() if json.loads(line)["status"] == "sample"]
ROWS203 = [json.loads(line) for path in sorted(ACTUAL203.glob("samples-*.jsonl"))
           for line in path.read_text().splitlines()]
ROWS += [row for row in ROWS203 if row["status"] == "sample"]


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
        if operations in [[("read32", target["unit"] + offset) for offset in (4, 0x3C)], [("read32", target["unit"] + 0x40 + offset) for offset in (4, 0x3C)]]:
            return list(self.header)
        raise AssertionError("Uncaptured read in the declared identity substage: " + repr(operations))


class ContentControls(unittest.TestCase):
    def test_all_80_exported_identity_substages_pass(self):
        self.assertEqual(len(ROWS), 80)
        for row in ROWS:
            with self.subTest(time=row["start_unix"]):
                client = CapturedIdentityClient(row)
                target = client.target
                with patch.object(content, "resolve_unit_resource", return_value=target["unit"]):
                    actual = content.current_content(client, target["owner"], target["definition"], target["entity"])
                self.assertEqual({key: actual[key] for key in target}, target)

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

    def test_native_entity_mask4_stays_fatal_with_both_tuples(self):
        client = CapturedIdentityClient(ROWS[0])
        client.before[0] |= 0x4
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

    def test_native_mask4_remains_fatal_even_when_backing_moves(self):
        target, words, _ = captured(ROWS[0])
        words[0] |= 0x4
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
        target, words, _ = captured(ROWS[0])
        target = dict(target, entity_flags=words[0], entity_table=[1, 192], content_links={})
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


class Actual203Controls(unittest.TestCase):
    """Refused captures cover initial tuples only; missing headers stay missing.

    The other cases are explicit fault injections into exported identity data,
    with the pool resolver excluded. They are not ordered positive PINE replay.
    """

    def test_three_actual_203_initial_refusals_pass_only_the_initial_guard(self):
        rows = [row for row in ROWS203 if row["status"] == "refused"]
        self.assertEqual(len(rows), 3)
        for row in rows:
            diagnostic = copy.deepcopy(row["diagnostic"])
            self.assertEqual(diagnostic["entity_before"][0], 0x9E030)
            self.assertEqual(diagnostic["entity_before"], diagnostic["entity_after"])
            content.require_initial(diagnostic["owner"], diagnostic["entity_before"], diagnostic)
            self.assertIsNone(diagnostic["header_pair"])
            self.assertIsNone(diagnostic["resolved_before"])

    def test_stable_pending_flag_does_not_hide_wrong_typed_header(self):
        client = CapturedIdentityClient(ROWS[-1])
        client.before[0] = client.after[0] = 0x9E030
        client.header[0] ^= 1
        with patch.object(content, "resolve_unit_resource", return_value=client.target["unit"]):
            with self.assertRaises(content.ContentIdentityError):
                content.current_content(client, client.target["owner"], client.target["definition"], client.target["entity"])

    def test_control_transition_between_independent_actual_flag_values_discards(self):
        row = next(row for row in reversed(ROWS) if captured(row)[1][0] == 0x9E020)
        target, words, _ = captured(row)
        words[0] = 0x9E030
        client = CapturedIdentityClient(row, final=words)
        with patch.object(content, "resolve_unit_resource", return_value=target["unit"]):
            with self.assertRaises(content.CoherenceRace):
                content.current_content(client, target["owner"], target["definition"], target["entity"])

    def test_final_typed_header_replacement_remains_fatal(self):
        class ChangedHeader(CapturedIdentityClient):
            def __init__(self, row):
                super().__init__(row)
                self.headers = 0

            def read_many(self, operations):
                if operations == [("read32", self.target["unit"] + offset) for offset in (4, 0x3C)]:
                    self.headers += 1
                    value = list(self.header)
                    if self.headers == 2:
                        value[1] ^= 8192
                    return value
                return super().read_many(operations)
        client = ChangedHeader(ROWS[-1])
        with patch.object(content, "resolve_unit_resource", return_value=client.target["unit"]):
            with self.assertRaises(content.ContentIdentityError):
                content.current_content(client, client.target["owner"], client.target["definition"], client.target["entity"])

    def test_consumed_link_drift_discards_even_when_root_and_typed_identity_hold(self):
        class LinkClient(CapturedIdentityClient):
            def read(self, operation, address):
                self.asserted = (operation, address)
                return 0x60010000

            def read_many(self, operations):
                if operations == [("read32", 0x10000)]:
                    return [0x60010040]
                return super().read_many(operations)
        client = LinkClient(ROWS[-1])
        def resolver(proxy, _handle):
            proxy.read("read32", 0x10000)  # Explicit synthetic link fault, not a captured native pool.
            return client.target["unit"]
        with patch.object(content, "resolve_unit_resource", resolver):
            with self.assertRaises(content.CoherenceRace) as raised:
                content.current_content(client, client.target["owner"], client.target["definition"], client.target["entity"])
        self.assertEqual(raised.exception.diagnostic["link_drift"][0]["after"], 0x60010040)

    def test_link_seen_to_change_and_return_still_discards(self):
        class Client:
            def __init__(self): self.calls = 0
            def read(self, _operation, _address):
                self.calls += 1
                return 10 if self.calls == 1 else 11
            def read_many(self, _operations): return [10]
        links = content.ContentLinks(Client())
        links.read("read32", 0x10000)
        links.read("read32", 0x10000)
        _, _, changed = links.recheck()
        self.assertEqual(changed, [dict(address=0x10000, before=10, after=11)])

    def test_final_entity_table_link_change_discards(self):
        class TableClient(CapturedIdentityClient):
            def __init__(self, row):
                super().__init__(row)
                self.tables = 0
            def read_many(self, operations):
                value = super().read_many(operations)
                if operations == [("read32", 0x01A1D9E8), ("read32", 0x01A1D9EC)]:
                    self.tables += 1
                    if self.tables == 2: value[0] += 192
                return value
        client = TableClient(ROWS[-1])
        with patch.object(content, "resolve_unit_resource", return_value=client.target["unit"]):
            with self.assertRaises(content.CoherenceRace):
                content.current_content(client, client.target["owner"], client.target["definition"], client.target["entity"])

    def test_whole_member_link_bracket_permits_movement_but_not_replacement(self):
        from read_candidate246 import require_member_links
        before = json.loads((ACTUAL203 / "view227-before.json").read_text())["member_positions"]
        moved = copy.deepcopy(before)
        moved["targets"][0]["position"][0] += 1
        require_member_links(before, moved)
        wrong = copy.deepcopy(moved)
        wrong["targets"][0]["owner"] ^= 8192
        with self.assertRaises(content.ContentIdentityError): require_member_links(before, wrong)
        for key in ["actor_address", "entity_address"]:
            changed = copy.deepcopy(moved)
            changed["targets"][0][key] += 192
            with self.assertRaises(content.CoherenceRace): require_member_links(before, changed)
        changed = copy.deepcopy(moved)
        changed["targets"][0]["entity_flags"] = "0009e030"
        if changed["targets"][0]["entity_flags"] == before["targets"][0]["entity_flags"]:
            changed["targets"][0]["entity_flags"] = "0009e020"
        with self.assertRaises(content.CoherenceRace): require_member_links(before, changed)

    def test_member_to_content_flag_race_keeps_both_actual_substages(self):
        from read_candidate246 import require_member_content
        row = ROWS[-1]
        member = copy.deepcopy(row["member_positions"]["targets"][0])
        target, words, _ = captured(row)
        target = dict(target, entity_flags=words[0] ^ 0x10)
        with self.assertRaises(content.CoherenceRace) as raised:
            require_member_content(member, target)
        self.assertEqual(raised.exception.diagnostic["member_before"], member)
        self.assertEqual(raised.exception.diagnostic["content_after"], target)


if __name__ == "__main__":
    unittest.main()
