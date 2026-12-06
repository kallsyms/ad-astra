import json
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from diff_bap_capture import load_frames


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
