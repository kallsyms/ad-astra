"""Interleaved live traces retain their explicit socket identity."""
import json
import sys
import tempfile
import unittest
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from diff_bap_capture import load_frames

class ConnectionIDs(unittest.TestCase):
    def test_interleaved_and_legacy(self):
        docs=[{'kind':'bap_connection'}, {'kind':'bap_frame','id':250},
              {'kind':'bap_connection'},
              {'kind':'bap_frame','id':250,'conn_index':0},
              {'kind':'bap_frame','id':250,'conn_index':1},
              {'kind':'bap_frame','id':250}]
        with tempfile.TemporaryDirectory() as d:
            p=Path(d)/'frames.jsonl'
            p.write_text('\n'.join(json.dumps(x) for x in docs))
            self.assertEqual([x.conn_index for x in load_frames(p)],[0,0,1,1])

if __name__=='__main__':unittest.main()
