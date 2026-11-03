import tempfile
import unittest
from pathlib import Path

from prepare_context110 import connection_for_session,field


class OriginalConnection(unittest.TestCase):
    def test_actual_logfmt_and_original_connection_order(self):
        with tempfile.TemporaryDirectory() as tmp:
            path=Path(tmp)/'stdout.log'
            path.write_text('time=2026-11-02T12:00:00Z level=INFO msg="v2 bap client connected" session_id=activity-own role=activity remote=172.30.234.20:34567\n')
            rows=[dict(kind='bap_connection',client='172.30.234.20:11111'),dict(kind='bap_connection',client='172.30.234.20:34567')]
            self.assertEqual(1,connection_for_session(rows,'activity-own',path))
            self.assertEqual(0,connection_for_session(rows[1:],'activity-own',path))

    def test_foreign_session_or_reused_address_refuses(self):
        with tempfile.TemporaryDirectory() as tmp:
            path=Path(tmp)/'stdout.log'
            path.write_text('msg="v2 bap client connected" session_id=foreign role=activity remote=172.30.234.20:34567\n')
            rows=[dict(kind='bap_connection',client='172.30.234.20:34567')]
            with self.assertRaises(RuntimeError):connection_for_session(rows,'activity-own',path)
            path.write_text('msg="v2 bap client connected" session_id=activity-own role=activity remote=172.30.234.20:34567\n')
            with self.assertRaises(RuntimeError):connection_for_session(rows*2,'activity-own',path)

    def test_state_event_unique_mapping_and_ambiguity(self):
        rows=[dict(kind='state_event',session_id='activity-own',conn_index=4)]
        self.assertEqual(4,connection_for_session(rows,'activity-own',Path('/absent-unused-log')))
        with self.assertRaises(RuntimeError):connection_for_session(rows+[dict(rows[0],conn_index=5)],'activity-own',Path('/absent'))

    def test_native_presence_and_offset_are_explicit(self):
        self.assertEqual(7,field([dict(offset='1',present=True,value=7)],'1'))
        for tree in ([dict(offset='1',present=False,value=7)],[dict(offset='0',present=True,value=7)],
                     [dict(offset='1',present=True,value=7)]*2):
            with self.assertRaises(RuntimeError):field(tree,'1')


if __name__=='__main__':unittest.main()
