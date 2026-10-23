import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import capture_presentation_timeline as timeline
from analyze_story_sensors import sensor_records


FIXTURES = Path(__file__).resolve().parents[2] / "v2/internal/bap/testdata/retail-presentation"
SCOPES = Path(__file__).resolve().parent / "fixtures/capture_presentation_scopes.json"


def fixture(name):
    return json.loads((FIXTURES / name).read_text())


def authority_record(anchor):
    return dict(payload_hex=anchor["record_payload_hex"], bits=anchor["bits"])


class PresentationTimelineTests(unittest.TestCase):
    def test_every_anchor_matches_original_complete_output_and_padded_byte_digest(self):
        # These bounded controller studies retain the entire original packet,
        # including unrelated authority. Do not infer their selection from the
        # anchors under test: the separate source scope also pins fixture bytes.
        scopes = json.loads(SCOPES.read_text())["fixtures"]
        visited_scopes = set()
        for path in FIXTURES.glob("*.json"):
            scope = scopes.get(path.name)
            if scope is not None:
                self.assertEqual(hashlib.sha256(path.read_bytes()).hexdigest(), scope["sha256"])
            for segment in json.loads(path.read_text())["segments"]:
                selected = None
                if scope is not None and segment["id"] in scope["segments"]:
                    selected = {tuple(row[name] for name in ("registry", "family", "index"))
                                for row in scope["segments"][segment["id"]]}
                    visited_scopes.add((path.name, segment["id"]))
                outputs = {}
                for output in segment["original_outputs"]:
                    raw = bytes.fromhex(output["inner_hex"])
                    self.assertEqual(hashlib.sha256(raw).hexdigest(), output["inner_sha256"])
                    outputs[output["id"]] = sensor_records(raw, include_payload=True)
                for anchor in segment["anchors"]:
                    with self.subTest(fixture=path.name, anchor=anchor["id"]):
                        stream = outputs[anchor["output_id"]]
                        record = stream["records"][anchor["record_index"]]
                        self.assertEqual((record["key"], record["variant"], record["index"]),
                                         tuple(anchor["resource"][name] for name in ("registry", "family", "index")))
                        self.assertEqual(record["payload_hex"], anchor["record_payload_hex"])
                        self.assertEqual(record["bits"], anchor["bits"])
                        self.assertEqual(hashlib.sha256(bytes.fromhex(record["payload_hex"])).hexdigest(),
                                         anchor["record_sha256"])
                        self.assertEqual(timeline.sequence_authority(record)[1], anchor["authority"])
                        self.assertEqual(stream["sequence"], anchor["header_sequence"])
                for output_id, stream in outputs.items():
                    present = {index for index, record in enumerate(stream["records"])
                               if record["variant"] == 5
                               and (selected is None or (record["key"], record["variant"], record["index"]) in selected)
                               and timeline.sequence_authority(record)[1] is not None}
                    with self.subTest(fixture=path.name, segment=segment["id"], output=output_id):
                        self.assertEqual(present, {anchor["record_index"] for anchor in segment["anchors"]
                                                 if anchor["output_id"] == output_id})
                self.assertTrue(all(row["kind"] != 3 and "identity" not in row.get("authority_prefix", {})
                                    for row in segment["original_inputs"]))
        self.assertEqual(visited_scopes, {(filename, segment) for filename, scope in scopes.items()
                                         for segment in scope["segments"]})

    def test_original_dark_within_authorities_have_independent_activation_clock(self):
        source = fixture("initial-brackets.json")
        segment = next(row for row in source["segments"] if row["id"] == "dark-within-startup")
        started = [row for row in segment["anchors"] if row["frame_order"] == 45006]
        self.assertEqual([row["resource"]["index"] for row in started], [1, 2, 3, 6, 12, 14])
        for row in started:
            reset, state = timeline.sequence_authority(authority_record(row))
            self.assertTrue(reset)
            self.assertEqual(state["start_tick"], 308)
            self.assertEqual(state["marker"], 0)
            self.assertEqual(row["header_sequence"], 309)
        retained = next(row for row in segment["anchors"]
                        if row["frame_order"] == 45462 and row["resource"]["index"] == 6)
        self.assertEqual(timeline.sequence_authority(authority_record(retained))[1]["start_tick"], 308)
        self.assertGreater(retained["header_sequence"], 309)

    def test_original_lair_argument_updates_preserve_activation(self):
        segment = fixture("devils-lair-brackets.json")["segments"][0]
        expected = {4142: (4975, 1), 5187: (6745, 2), 6187: (8661, 4)}
        for frame, (outer, mask) in expected.items():
            row = next(row for row in segment["anchors"]
                       if row["frame_order"] == frame and row["resource"] ==
                       dict(registry="c65adeef", family=5, index=0))
            state = timeline.sequence_authority(authority_record(row))[1]
            self.assertEqual((state["start_tick"], state["marker"], state["arguments"]),
                             (4974, 0, [mask]))
            self.assertEqual(row["header_sequence"], outer)

    def test_absent_truncated_and_wrong_extent_records_are_rejected(self):
        self.assertEqual(timeline.sequence_authority(dict(payload_hex="80", bits=2)), (True, None))
        for record in [dict(payload_hex="80", bits=3), dict(payload_hex="c0", bits=99),
                       dict(payload_hex="not-hex", bits=99)]:
            with self.subTest(record=record), self.assertRaises(ValueError):
                timeline.sequence_authority(record)

    def test_original_inputs_keep_selector_and_complete_schema_bytes(self):
        segment = fixture("ishtar-brackets.json")["segments"][0]
        requests = [row for row in segment["original_inputs"] if row["frame_order"] == 16235]
        self.assertEqual([row["kind"] for row in requests], [0x12, 0x12, 6])
        for row in requests:
            original = bytes.fromhex(row["inner_hex"])
            self.assertEqual(hashlib.sha256(original).hexdigest(), row["inner_sha256"])
            self.assertEqual(original[:4].hex(), row["request_selector_hex"])
            self.assertEqual(original[4:].hex(), row["schema_hex"])
        self.assertEqual(requests[-1]["first_sensor_only"]["variant"], 4)
        self.assertEqual(requests[-1]["first_sensor_only"]["index"], 20)

    def test_public_input_and_primary_output_keep_distinct_connection_ownership(self):
        for filename, ident, input_frame, input_connection, output_connection in [
                ("venus-mars-brackets.json", "eye-conflux-output-gap", 31865, 16, 14),
                ("venus-mars-brackets.json", "garden-spire-tower", 55958, 27, 24),
                ("earth-moon-july-brackets.json", "chamber-first-scan", 38737, 12, 11)]:
            segment = next(row for row in fixture(filename)["segments"] if row["id"] == ident)
            observed = [row for row in segment["original_inputs"] if row["frame_order"] == input_frame]
            self.assertTrue(observed)
            self.assertEqual({row["conn_index"] for row in observed}, {input_connection})
            requested = [row for row in segment["anchors"] if row["anchor_role"] == "requested_primary_boundary"]
            self.assertEqual({row["conn_index"] for row in requested}, {output_connection})

    def test_startup_world_globals_interval_bytes_are_original_boundaries(self):
        expected = {"restoration-startup": 2124, "dark-within-startup": 44954,
                    "warmind-startup": 55081, "dark-beyond-startup": 557}
        segments = fixture("initial-brackets.json")["segments"] + fixture("dark-beyond-brackets.json")["segments"]
        for segment in segments:
            if segment["id"] not in expected:
                continue
            boundary = next(row for row in segment["boundaries"]
                            if row["type"] == "original_world_globals" and
                            row["frame_order"] == expected[segment["id"]])
            self.assertEqual(boundary["inner_hex"], "a164000000")
            self.assertEqual(hashlib.sha256(bytes.fromhex(boundary["inner_hex"])).hexdigest(),
                             boundary["inner_sha256"])

    def test_warmind_terminal_voice_uses_original_59173_not_phase_frame_59164(self):
        segment = next(row for row in fixture("initial-brackets.json")["segments"]
                       if row["id"] == "warmind-array-output-gap")
        voice = next(row for row in segment["anchors"] if row["resource"] ==
                     dict(registry="82945a01", family=5, index=16))
        self.assertEqual((voice["frame_order"], voice["record_index"], voice["header_sequence"]),
                         (59173, 0, 5387))
        self.assertEqual(timeline.sequence_authority(authority_record(voice))[1]["start_tick"], 5386)
        self.assertEqual(voice["record_sha256"],
                         "e6643f8aabd719d1880b1fe3edacc4cdf60359c452aaf436eda7b45b19828854")
        earlier = [row for row in segment["original_outputs"] if row["frame_order"] == 59164]
        self.assertEqual(len(earlier), 2)
        self.assertTrue(all(record["variant"] != 5 for row in earlier
                            for record in sensor_records(bytes.fromhex(row["inner_hex"]))["records"]))

    def test_bracket_selection_keeps_context_outputs_and_rejects_missing_coordinates(self):
        original = fixture("ishtar-brackets.json")
        spec = dict(id="bounded", conn_index=2, anchor_frames=[16241], input_windows=[[16225, 16250]])
        selected = timeline.select_brackets(original, [spec])["segments"][0]
        self.assertEqual([row["frame_order"] for row in selected["anchors"]], [16241])
        self.assertTrue(any(not row["anchor_ids"] for row in selected["original_outputs"]))
        spec["conn_index"] = 99
        with self.assertRaisesRegex(ValueError, "no F5 observation"):
            timeline.select_brackets(original, [spec])
        spec.update(conn_index=2, input_windows=[[10, 1]])
        with self.assertRaisesRegex(ValueError, "ordered"):
            timeline.select_brackets(original, [spec])

    def test_timestamp_precision_and_same_packet_order_are_preserved(self):
        rows = [dict(kind="bap_connection"),
                dict(kind="bap_frame", id=8, frame_order=3, frame_offset=100, frame_ts="1781652272.546958"),
                dict(kind="bap_frame", id=8, frame_order=3, frame_offset=20, frame_ts="1781652272.546958")]
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "capture.jsonl"
            path.write_text("\n".join(json.dumps(row) for row in rows))
            decoded = timeline.observations(path)
            self.assertEqual([row["frame_offset"] for row in decoded], [20, 100])
            self.assertEqual(decoded[0]["timestamp_us"], 1781652272546958)
            for first, last, connections in [(5, 1, []), (None, None, [-1])]:
                with self.assertRaises(ValueError):
                    timeline.observations(path, first, last, connections)

    def test_malformed_cli_has_actionable_error_without_traceback(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "capture.jsonl"
            path.write_text("[]\n")
            result = subprocess.run([sys.executable, str(Path(timeline.__file__)), str(path),
                "--segment-id", "bad", "--output", str(Path(directory) / "out.json")],
                capture_output=True, text=True)
            self.assertEqual(result.returncode, 2)
            self.assertIn("not an object", result.stderr)
            self.assertNotIn("Traceback", result.stderr)


if __name__ == "__main__":
    unittest.main()
