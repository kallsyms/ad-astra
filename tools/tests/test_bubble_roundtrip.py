"""Tests for bubble roundtrip verification windows, authority prefixes, and entity exchange."""

import copy
import json
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from verify_bubble_roundtrip import (
    analyze,
    authority,
    read_activity_sessions,
    verify_entity_exchange,
)

ROOT = Path(__file__).resolve().parents[2]
CAPTURE = ROOT / "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"


def current_event(index, ordinal=0):
    return {
        "kind": 0x15,
        "client": True,
        "selector": 0,
        "authority": {"current": {"index": index, "ordinal": ordinal}},
    }


def exchange_event(kind, mask, *, source=None, epoch=None):
    event = {
        "kind": kind,
        "client": kind in (0x19, 0x20, 0x1A),
        "entity_mask": f"{mask:x}",
        "mask_kind": 5,
    }
    if event["client"]:
        event["selector"] = 0
    if source is not None:
        event["source_slot"] = source
    if epoch is not None:
        event["epoch"] = epoch
    return event


class BubbleWindowTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        # Independent hardware roundtrip, restricted to its original admission.
        rows, connection = [], -1
        for line in CAPTURE.read_text().splitlines():
            row = json.loads(line)
            if row.get("kind") == "bap_connection":
                connection += 1
            if row.get("kind") == "bap_frame" and row.get("conn_index", connection) == 1:
                rows.append({**row, "conn_index": 1})
        cls.rows = rows

    def trace(self, directory, rows=None):
        path = Path(directory) / "trace.jsonl"
        selected = self.rows if rows is None else rows
        path.write_text("".join(json.dumps(row) + "\n" for row in selected))
        return path

    def window_start(self, session):
        seed = next(event for event in session["events"] if event["client"] and event["kind"] == 0x15)
        request = next(
            event for event in session["events"] if event["client"] and event["kind"] == 0x20
        )
        self.assertLess(seed["time"], request["time"])
        return (seed["time"] + request["time"]) / 2

    def test_before_window_current_is_context_not_a_new_crossing(self):
        with tempfile.TemporaryDirectory() as directory:
            path = self.trace(directory)
            complete = read_activity_sessions(path, decode_sensor_state=False)[1]
            since = self.window_start(complete)
            window = read_activity_sessions(path, since=since, decode_sensor_state=False)[1]
            self.assertTrue(window["transitions"][0]["context_only"])
            self.assertTrue(any(event["kind"] == 0x15 for event in window["context_events"]))
            result = analyze(path, since=since)
            self.assertTrue(result["passed"], result.get("checks"))
            proof = result["verification_window"]
            self.assertGreater(proof["context_events"], 0)
            self.assertLess(proof["initial_current_reference"]["time"], since)
            self.assertTrue(
                all(crossing["time"] >= since for crossing in proof["observed_crossings"])
            )

    def test_earlier_roundtrip_cannot_satisfy_a_new_window(self):
        with tempfile.TemporaryDirectory() as directory:
            path = self.trace(directory)
            session = read_activity_sessions(path, decode_sensor_state=False)[1]
            self.assertFalse(analyze(path, since=session["last_client"] + 1)["passed"])

    def test_new_admission_cannot_reuse_previous_current_reference(self):
        with tempfile.TemporaryDirectory() as directory:
            path = self.trace(directory)
            session = read_activity_sessions(path, decode_sensor_state=False)[1]
            since = self.window_start(session)
            source = next(
                row
                for row in self.rows
                if row["direction"] == "server_to_client"
                and int.from_bytes(bytes.fromhex(row["payload_hex"])[9:13], "big") == 4
            )
            payload = bytearray.fromhex(source["payload_hex"])
            payload[1:9] = b"foreign!"
            new_admission = {
                **source,
                "frame_ts": since - 0.0001,
                "frame_order": 1000000,
                "payload_hex": payload.hex(),
            }
            rows = copy.deepcopy(self.rows)
            index = next(idx for idx, row in enumerate(rows) if row["frame_ts"] >= since)
            rows.insert(index, new_admission)
            path = self.trace(directory, rows)
            result = analyze(path, since=since)
            self.assertFalse(result["passed"])
            parsed = read_activity_sessions(path, since=since, decode_sensor_state=False)[1]
            self.assertEqual(len(parsed["admissions"]), 2)

    def test_later_admission_traffic_cannot_supply_plaza_dwell(self):
        with tempfile.TemporaryDirectory() as directory:
            path = self.trace(directory)
            session = read_activity_sessions(path, decode_sensor_state=False)[1]
            returned_at = session["transitions"][2]["time"]
            source = next(
                row
                for row in self.rows
                if row["direction"] == "server_to_client"
                and int.from_bytes(bytes.fromhex(row["payload_hex"])[9:13], "big") == 4
            )
            payload = bytearray.fromhex(source["payload_hex"])
            payload[1:9] = b"foreign!"
            boundary = {
                **source,
                "frame_ts": returned_at + 5,
                "frame_order": 1000000,
                "payload_hex": payload.hex(),
            }
            rows = copy.deepcopy(self.rows)
            index = next(
                idx for idx, row in enumerate(rows) if row["frame_ts"] >= boundary["frame_ts"]
            )
            rows.insert(index, boundary)
            path = self.trace(directory, rows)
            result = analyze(path)
            self.assertFalse(result["passed"])
            self.assertFalse(result["checks"]["same_admission"])
            self.assertFalse(result["checks"]["plaza_dwell"])


class IntroAuthorityPrefixTests(unittest.TestCase):
    def test_combined_goal_delta_keeps_current_reference(self):
        payload = bytes.fromhex(
            "b1c7abb08cd6000001c1480102393b8afffffffea1cc021c7abb08cd600000f600"
        )
        with self.assertRaises(ValueError):
            authority(payload)
        result = authority(payload, allow_unparsed_tail=True)
        self.assertEqual(result["current"]["index"], 112)
        self.assertEqual(result["state"], 5)
        self.assertGreater(result["unparsed_tail_bit"], 0)

    def test_tail_only_delta_has_no_new_bubble_reference(self):
        # Orbis Lords' Watch C15, frame 15931, with both trailing blocks.
        payload = bytes.fromhex("94030003957340254ac6c8d1d4000e55c8")
        self.assertEqual(authority(payload, allow_unparsed_tail=True),
                         {"unparsed_tail_bit": 3})
        with self.assertRaises(ValueError):
            authority(payload)
        with self.assertRaisesRegex(ValueError, "truncated"):
            authority(payload[:-1], allow_unparsed_tail=True)


class EntityExchangeTests(unittest.TestCase):
    def sequence(self, first=1, coalesced=False):
        events = [current_event(24), exchange_event(0x20, 1, source=3)]
        if coalesced:
            events += [
                exchange_event(0x19, 2, source=3),
                exchange_event(0x17, 3, epoch=first),
            ]
        else:
            events += [
                exchange_event(0x17, 1, epoch=first),
                exchange_event(0x19, 2, source=3),
                exchange_event(0x17, 2, epoch=first),
            ]
        events += [
            current_event(16),
            exchange_event(0x1A, 3),
            exchange_event(0x18, 3, epoch=(first + 1) % 256),
            exchange_event(0x20, 4, source=2),
            exchange_event(0x17, 4, epoch=(first + 2) % 256),
            exchange_event(0x1A, 4),
            exchange_event(0x18, 4, epoch=(first + 3) % 256),
        ]
        return events

    def test_fragmented_coalesced_and_wrapped_epochs(self):
        for first in (1, 254, 255):
            for coalesced in (False, True):
                with self.subTest(first=first, coalesced=coalesced):
                    self.assertTrue(verify_entity_exchange(self.sequence(first, coalesced)))

    def test_duplicate_request_needs_no_new_claim(self):
        events = self.sequence()
        events.insert(3, exchange_event(0x20, 1, source=3))
        self.assertTrue(verify_entity_exchange(events))
        events.insert(4, exchange_event(0x17, 1, epoch=1))
        self.assertFalse(verify_entity_exchange(events))

    def test_late_fragment_uses_epoch_after_purge(self):
        events = self.sequence()
        events[3:5] = [
            current_event(16),
            exchange_event(0x1A, 1),
            exchange_event(0x18, 1, epoch=2),
            exchange_event(0x19, 2, source=3),
            exchange_event(0x17, 2, epoch=2),
        ]
        for event in events[8:]:
            if "epoch" in event:
                event["epoch"] += 1
        self.assertTrue(verify_entity_exchange(events))
        events[7]["epoch"] = 1
        self.assertFalse(verify_entity_exchange(events))

    def test_epoch_mask_source_and_selector_failures(self):
        cases = [
            ("epoch", 0, 4),
            ("epoch", 3, 4),
            ("entity_mask", "8", 4),
            ("source_slot", 2, 3),
            ("selector", 1, 3),
            ("mask_kind", 4, 7),
        ]
        for field, value, index in cases:
            events = self.sequence()
            events[index][field] = value
            with self.subTest(field=field, value=value):
                self.assertFalse(verify_entity_exchange(events))

    def test_same_map_reentry_resets_claimed_bits_but_slice_change_does_not(self):
        events = self.sequence()
        events += [
            current_event(24),
            exchange_event(0x20, 1, source=3),
            exchange_event(0x17, 1, epoch=5),
        ]
        self.assertTrue(verify_entity_exchange(events))
        for clear in (current_event(24, -1), current_event(-1)):
            trial = copy.deepcopy(events)
            trial += [
                clear,
                current_event(24),
                exchange_event(0x20, 1, source=3),
                exchange_event(0x17, 1, epoch=6),
            ]
            self.assertTrue(verify_entity_exchange(trial))
        events += [
            current_event(25),
            exchange_event(0x20, 1, source=3),
            exchange_event(0x17, 1, epoch=6),
        ]
        self.assertFalse(verify_entity_exchange(events))

    def test_overlapping_pending_sources_are_ambiguous(self):
        events = self.sequence()
        events += [
            current_event(24),
            exchange_event(0x20, 8, source=3),
            current_event(16),
            exchange_event(0x20, 8, source=2),
            exchange_event(0x17, 8, epoch=5),
        ]
        self.assertFalse(verify_entity_exchange(events))

    def scoped(self, events, admission=10):
        return [
            {**event, "admission_frame": admission, "admission_token": "owned"}
            for event in events
        ]

    def test_same_admission_context_seeds_initial_selector_and_slot(self):
        events = self.scoped(self.sequence())
        self.assertFalse(verify_entity_exchange(events[1:]))
        self.assertTrue(verify_entity_exchange(events[1:], context=events[:1]))

    def test_context_claims_and_purges_do_not_count_as_new_observations(self):
        events = self.scoped(self.sequence())
        self.assertFalse(verify_entity_exchange(events[5:], context=events[:5]))
        self.assertFalse(verify_entity_exchange([events[-1]], context=events[:-1]))

    def test_foreign_admission_cannot_supply_context(self):
        events = self.scoped(self.sequence())
        for change in ({"admission_frame": 9}, {"admission_token": "foreign"}):
            context = [{**events[0], **change}]
            with self.subTest(change=change):
                self.assertFalse(verify_entity_exchange(events[1:], context=context))

    def test_context_preserves_epoch_and_departure_failures(self):
        events = self.scoped(self.sequence())
        events[4]["epoch"] = 0
        self.assertFalse(verify_entity_exchange(events[4:], context=events[:4]))
        events = self.scoped(self.sequence())
        departed = self.scoped([{"kind": 0x0E, "client": True}])
        self.assertFalse(verify_entity_exchange(events[1:], context=events[:1] + departed))


if __name__ == "__main__":
    unittest.main()
