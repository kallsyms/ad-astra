"""Tests for PS3 capture TCP reassembly, P2P keylog parsing, and trace connection IDs."""

import json
from pathlib import Path
import struct
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from diff_bap_capture import load_frames
from ps3_decrypt_capture import decrypt_bap_direction_docs, reassemble, reassemble_with_spans
from ps3_p2p_keylog import (
    DEFAULT_LOG_PATH,
    MAGIC,
    RECORD_SIZE,
    logger_code,
    patches,
    read_records,
)


class ReassemblyTests(unittest.TestCase):
    def test_partial_retransmit_does_not_rewind_end(self):
        segments = [(100, b"abcdef"), (103, b"defgh"), (108, b"ijkl")]
        self.assertEqual(reassemble(segments), b"abcdefghijkl")
        data, spans = reassemble_with_spans(
            [(seq, payload, float(idx), idx) for idx, (seq, payload) in enumerate(segments)]
        )
        self.assertEqual(data, b"abcdefghijkl")
        self.assertEqual(spans, [(0, 6, 0.0, 0), (6, 8, 1.0, 1), (8, 12, 2.0, 2)])

    def test_contained_duplicate_and_out_of_order(self):
        segments = [(108, b"ijkl"), (100, b"abcdef"), (102, b"cd"), (103, b"defgh")]
        self.assertEqual(reassemble(segments), b"abcdefghijkl")
        self.assertEqual(
            reassemble_with_spans([(seq, payload, 0.0, 0) for seq, payload in segments])[0],
            b"abcdefghijkl",
        )

    def test_delivery_time_respects_tcp_prefix(self):
        frame = b"\x01\x02" + struct.pack("!IHI", 6, 9, 0)
        docs = decrypt_bap_direction_docs(
            frame + frame,
            "server_to_client",
            b"",
            b"",
            [(0, 6, 1.0, 1), (6, 12, 3.0, 3), (12, 24, 2.0, 2)],
        )
        self.assertEqual([doc["frame_ts"] for doc in docs], [3.0, 3.0])
        self.assertEqual([doc["frame_order"] for doc in docs], [1, 2])

    def test_incomplete_stream_is_reported(self):
        docs = decrypt_bap_direction_docs(b"bad", "server_to_client", b"", b"", [])
        self.assertEqual(docs[-1]["kind"], "bap_stream_error")
        self.assertEqual(docs[-1]["remaining_bytes"], 3)


class P2PKeylogTests(unittest.TestCase):
    def make_record(self):
        buf = bytearray(RECORD_SIZE)
        buf[:8] = MAGIC
        struct.pack_into(">IIQQ", buf, 8, RECORD_SIZE, 0x3020000, 12345, 0xB565C8)
        buf[32:72] = bytes(range(40))
        struct.pack_into(">I", buf, 72, 24)
        buf[76:100] = bytes(range(40, 64))
        struct.pack_into(">I", buf, 108, 24)
        return buf

    def test_multiple_sessions_and_key_lengths(self):
        rows = list(read_records(self.make_record() * 2))
        self.assertEqual([row["offset"] for row in rows], [0, RECORD_SIZE])
        self.assertEqual(rows[0]["security_id"], bytes(range(8)).hex())
        self.assertEqual(rows[0]["cipher_key"], bytes(range(24, 40)).hex())
        self.assertEqual(rows[0]["hmac_key"], bytes(range(40, 64)).hex())
        self.assertEqual(rows[0]["caller"], "0x00b565c8")
        self.assertEqual(rows[0]["timebase_ticks"], 12345)

    def test_corrupt_or_partial_log_is_not_silently_accepted(self):
        for cut in range(1, RECORD_SIZE):
            with self.assertRaises(ValueError):
                list(read_records(self.make_record()[:cut]))
        for offset, value in [(0, 0), (8, 1), (72, 0), (72, 33)]:
            buf = self.make_record()
            struct.pack_into(">I", buf, offset, value)
            with self.assertRaises(ValueError):
                list(read_records(buf))

    def test_path_and_binary_guards(self):
        self.assertEqual(DEFAULT_LOG_PATH, "/dev_hdd1/d1-p2p-keys.bin")
        self.assertIn(b"/dev_hdd1/d1-p2p-keys.bin\0", logger_code())
        self.assertIn(
            b"/dev_hdd0/game/NPUB31202/USRDIR/keys.bin\0",
            logger_code("/dev_hdd0/game/NPUB31202/USRDIR/keys.bin"),
        )
        invalid_paths = [
            "relative.bin",
            "/dev_hdd0/../keys.bin",
            "/dev_hdd0/a\0b",
            "/dev_usb000/keys.bin",
            "/dev_hdd0/" + "a" * 100,
        ]
        for path in invalid_paths:
            with self.assertRaises(ValueError):
                logger_code(path)
        with self.assertRaises(ValueError):
            patches(b"not a Destiny ELF")


class TraceConnectionIDTests(unittest.TestCase):
    def test_interleaved_and_legacy_connection_indices(self):
        docs = [
            {"kind": "bap_connection"},
            {"kind": "bap_frame", "id": 250},
            {"kind": "bap_connection"},
            {"kind": "bap_frame", "id": 250, "conn_index": 0},
            {"kind": "bap_frame", "id": 250, "conn_index": 1},
            {"kind": "bap_frame", "id": 250},
        ]
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "frames.jsonl"
            path.write_text("\n".join(json.dumps(doc) for doc in docs))
            self.assertEqual([frame.conn_index for frame in load_frames(path)], [0, 0, 1, 1])


if __name__ == "__main__":
    unittest.main()
