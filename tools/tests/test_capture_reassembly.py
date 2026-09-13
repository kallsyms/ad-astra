"""TCP overlaps must preserve byte offsets and the original timing spans."""
import sys
import struct
import unittest
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from ps3_decrypt_capture import reassemble, reassemble_with_spans, decrypt_bap_direction_docs

class ReassemblyTests(unittest.TestCase):
    def test_partial_retransmit_does_not_rewind_end(self):
        segments = [(100, b'abcdef'), (103, b'defgh'), (108, b'ijkl')]
        self.assertEqual(reassemble(segments), b'abcdefghijkl')
        data, spans = reassemble_with_spans([(s,p,float(i),i) for i,(s,p) in enumerate(segments)])
        self.assertEqual(data, b'abcdefghijkl')
        self.assertEqual(spans, [(0,6,0.0,0),(6,8,1.0,1),(8,12,2.0,2)])

    def test_contained_duplicate_and_out_of_order(self):
        segments = [(108,b'ijkl'),(100,b'abcdef'),(102,b'cd'),(103,b'defgh')]
        self.assertEqual(reassemble(segments), b'abcdefghijkl')
        self.assertEqual(reassemble_with_spans([(s,p,0.0,0) for s,p in segments])[0], b'abcdefghijkl')

    def test_delivery_time_respects_tcp_prefix(self):
        frame = b'\x01\x02' + struct.pack('!IHI', 6, 9, 0)
        docs = decrypt_bap_direction_docs(frame+frame, 'server_to_client', b'', b'',
            [(0,6,1.0,1),(6,12,3.0,3),(12,24,2.0,2)])
        self.assertEqual([x['frame_ts'] for x in docs], [3.0,3.0])
        self.assertEqual([x['frame_order'] for x in docs], [1,2])

    def test_incomplete_stream_is_reported(self):
        docs = decrypt_bap_direction_docs(b'bad', 'server_to_client', b'', b'', [])
        self.assertEqual(docs[-1]['kind'], 'bap_stream_error')
        self.assertEqual(docs[-1]['remaining_bytes'], 3)

if __name__ == '__main__':
    unittest.main()
