"""Finite controls using closed076 originals; no live game or input is required."""
import copy
import importlib.util
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent


def module(name):
    spec = importlib.util.spec_from_file_location(name, HERE / (name + ".py"))
    result = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(result)
    return result


VIEWS = module("control_views078")
C03 = module("c03_identity078")


class OriginalFrameControls(unittest.TestCase):
    def fixture(self):
        def header(ip):
            return dict(kind="bap_connection", client=ip + ":1234")
        def frame(connection, timestamp, kind, message_id=8):
            payload = bytes(8) + b"\1" + kind.to_bytes(4, "big") + bytes(8)
            return dict(kind="bap_frame", direction="client_to_server", id=message_id,
                        conn_index=connection, frame_ts=timestamp, frame_order=timestamp,
                        payload_hex=payload.hex())
        rows = [header("172.31.176.20"), header("172.31.176.99"), header("172.31.176.21"),
                frame(0, 101, 6), frame(1, 102, 6), frame(0, 103, 777),
                frame(2, 104, 6), frame(0, 105, 0, message_id=0x2A),
                frame(2, 106, 0, message_id=0xFA)]
        source = "".join(json.dumps(row) + "\n" for row in rows)
        outputs = {role: io.StringIO() for role in ("subject", "observer")}
        VIEWS.write_views(io.StringIO(source), outputs,
                          {"172.31.176.20": "subject", "172.31.176.21": "observer"})
        return rows, source, {key: value.getvalue() for key, value in outputs.items()}

    def test_kind6_unrecognized_kind_and_other_client_ids_remain_original(self):
        rows, _, views = self.fixture()
        for role in views:
            self.assertEqual([json.loads(line) for line in views[role].splitlines()[:3]], rows[:3])
            self.assertTrue(all(line + "\n" in views[role] for line in
                                [json.dumps(rows[7])]))
        self.assertIn(json.dumps(rows[3]) + "\n", views["subject"])
        self.assertIn(json.dumps(rows[5]) + "\n", views["subject"])
        self.assertIn(json.dumps(rows[8]) + "\n", views["observer"])
        self.assertNotIn(json.dumps(rows[4]), views["subject"])
        self.assertNotIn(json.dumps(rows[4]), views["observer"])

    def test_canonical_freshness_equals_the_original_connection(self):
        from verify_bubble_roundtrip import read_activity_sessions
        _, source, views = self.fixture()
        with tempfile.TemporaryDirectory() as name:
            root = Path(name)
            original = root / "original.jsonl"
            original.write_text(source)
            full = read_activity_sessions(original, decode_sensor_state=False)
            for role, connection in (("subject", 0), ("observer", 2)):
                path = root / (role + ".jsonl")
                path.write_text(views[role])
                actual = read_activity_sessions(path, decode_sensor_state=False)
                self.assertEqual(actual[connection]["last_client"], full[connection]["last_client"])

    def test_partial_final_line_does_not_invent_a_frame(self):
        _, source, expected = self.fixture()
        outputs = {role: io.StringIO() for role in expected}
        VIEWS.write_views(io.StringIO(source + '{"kind":"bap_frame"'), outputs,
                          {"172.31.176.20": "subject", "172.31.176.21": "observer"})
        self.assertEqual({key: value.getvalue() for key, value in outputs.items()}, expected)


class FullNativeIdentityControls(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.elf = HERE.parents[3] / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
        cls.captured = C03.capture("a3950x", Path(
            "/home/nickgregory/d1-visual-semantics-20261026/infrastructure/"
            "boolean-interaction076/evidence/server/traces-normal076/decrypted_bap.jsonl"))
        cls.native = C03.NativeSchemaReader(C03.ElfImageClient(cls.elf, 0x10000))

    def test_all_originals_equal_independently_decoded_root_rows(self):
        result = C03.decode_capture(self.captured, self.elf)
        expected = json.loads((HERE / "root-c03-hardware076.json").read_text())
        self.assertEqual(result["rows"], expected["rows"])
        self.assertEqual(len(result["rows"]), 9)

    def test_declared_length_token_and_padding_mismatches_refuse(self):
        for index, message in ((16, "length mismatch"), (0, "token mismatch"),
                               (-1, "zero padding")):
            with self.subTest(index=index):
                row = copy.deepcopy(self.captured["rows"][0])
                payload = bytearray.fromhex(row["payload_hex"])
                payload[index] ^= 1
                row["payload_hex"] = payload.hex()
                with self.assertRaisesRegex(ValueError, message):
                    C03.decode_row(self.native, row)

    def test_missing_participant_and_foreign_account_refuse(self):
        captured = copy.deepcopy(self.captured)
        original = C03.decode_capture(captured, self.elf)
        subject_frames = {row["frame"] for row in original["rows"]
                          if row["character"] == "2000000021f35ec8"}
        captured["rows"] = [row for row in captured["rows"] if row["frame_order"] in subject_frames]
        with self.assertRaisesRegex(ValueError, "both owned identities"):
            C03.decode_capture(captured, self.elf)
        with patch.dict(C03.EXPECTED, {"2000000031f35ec8": "400000001abad13f"}):
            with self.assertRaisesRegex(ValueError, "differs from the owned pair"):
                C03.decode_row(self.native, self.captured["rows"][0])


if __name__ == "__main__":
    unittest.main()
