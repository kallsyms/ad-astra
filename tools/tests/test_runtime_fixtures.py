import json
import sys
import unittest
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from build_runtime_fixtures import normalized_rows

class RuntimeFixturesTest(unittest.TestCase):
    def test_grouped_connection_identity_without_private_metadata(self):
        rows = [{"kind":"bap_connection", "client":"private", "nonce":"secret"},
                {"kind":"bap_frame", "id":9, "payload_hex":"00"},
                {"kind":"bap_connection"},
                {"kind":"bap_frame", "id":8, "payload_hex":"01"}]
        out=list(normalized_rows(map(json.dumps, rows)))
        self.assertEqual(out[0], {"kind":"bap_connection"})
        self.assertEqual([r["conn_index"] for r in out if r["kind"]=="bap_frame"], [0,1])
        self.assertNotIn("secret", json.dumps(out))
    def test_explicit_interleaved_connections_preserved(self):
        rows=[{"kind":"bap_frame", "conn_index":x,"id":9} for x in [13,16,13,0]]
        self.assertEqual([r["conn_index"] for r in normalized_rows(map(json.dumps, rows))], [13,16,13,0])
    def test_missing_identity_rejected(self):
        with self.assertRaises(ValueError): list(normalized_rows([json.dumps({"kind":"bap_frame"})]))
