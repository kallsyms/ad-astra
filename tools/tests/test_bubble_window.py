import copy
import json
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from verify_bubble_roundtrip import analyze, read_activity_sessions


ROOT = Path(__file__).resolve().parents[2]
CAPTURE = ROOT / "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl"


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
        path.write_text("".join(json.dumps(row) + "\n" for row in (self.rows if rows is None else rows)))
        return path

    def window_start(self, session):
        seed = next(event for event in session["events"] if event["client"] and event["kind"] == 0x15)
        request = next(event for event in session["events"] if event["client"] and event["kind"] == 0x20)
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
            self.assertTrue(all(crossing["time"] >= since for crossing in proof["observed_crossings"]))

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
            # A new S04 on the same connection starts a new identity lifetime.
            # Keep later native request/response bytes unchanged and provide no
            # new initial C15: the old admission's Plaza seed must not qualify it.
            source = next(row for row in self.rows if row["direction"] == "server_to_client"
                          and int.from_bytes(bytes.fromhex(row["payload_hex"])[9:13], "big") == 4)
            payload = bytearray.fromhex(source["payload_hex"])
            payload[1:9] = b"foreign!"
            new_admission = {**source, "frame_ts": since - 0.0001, "frame_order": 1000000,
                             "payload_hex": payload.hex()}
            rows = copy.deepcopy(self.rows)
            index = next(index for index, row in enumerate(rows) if row["frame_ts"] >= since)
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
            source = next(row for row in self.rows if row["direction"] == "server_to_client"
                          and int.from_bytes(bytes.fromhex(row["payload_hex"])[9:13], "big") == 4)
            payload = bytearray.fromhex(source["payload_hex"])
            payload[1:9] = b"foreign!"
            boundary = {**source, "frame_ts": returned_at + 5, "frame_order": 1000000,
                        "payload_hex": payload.hex()}
            rows = copy.deepcopy(self.rows)
            index = next(index for index, row in enumerate(rows) if row["frame_ts"] >= boundary["frame_ts"])
            rows.insert(index, boundary)
            path = self.trace(directory, rows)
            result = analyze(path)
            self.assertFalse(result["passed"])
            self.assertFalse(result["checks"]["same_admission"])
            self.assertFalse(result["checks"]["plaza_dwell"])


if __name__ == "__main__":
    unittest.main()
