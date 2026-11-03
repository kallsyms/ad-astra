"""Pre-entry refusals for the fixed assistance/context/block wrappers."""
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import Mock, patch

import ready_block006 as block
import ready_context005 as context
import start_assist004 as assistance


class WrapperTests(unittest.TestCase):
    def test_existing_field_block_refuses_before_any_request(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / 'evidence/phase-once').mkdir(parents=True)
            arguments = ['ready_block006.py', '--root', str(root), '--view-command', 'unused',
                         '--image', 'unused', '--run-id', 'once']
            with patch.object(sys, 'argv', arguments), self.assertRaises(FileExistsError):
                block.main()
            self.assertEqual(list((root / 'evidence/phase-once').iterdir()), [])

    def test_wrong_binary_refuses_before_inspection_or_field_output(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / 'bin').mkdir()
            (root / 'bin/d1-v2-server-malok-phase2-001').write_bytes(b'wrong binary')
            arguments = ['ready_block006.py', '--root', str(root), '--view-command', 'unused',
                         '--image', 'unused', '--run-id', 'fresh']
            with patch.object(sys, 'argv', arguments), self.assertRaisesRegex(RuntimeError, 'binary differs'):
                block.main()
            self.assertFalse((root / 'probe').exists())
            self.assertFalse((root / 'evidence').exists())

    def test_context_refuses_foreign_native_receipt_before_reader(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / 'assist004-scale.json').write_text(json.dumps(dict(status='applied', pid=99)))
            native = Mock()
            with patch.object(context, 'Path', return_value=root), \
                    patch.object(context, 'process_identity', return_value=(12, 34)), \
                    patch.object(context.native_reader001, 'main', native), \
                    self.assertRaisesRegex(RuntimeError, 'same-native assistance'):
                context.main()
            native.assert_not_called()

    def test_existing_assist_receipt_refuses_before_connect_or_write(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / 'assist004-scale.json').write_text('{}')
            client = Mock()
            with patch.object(assistance, 'Path', return_value=root), \
                    patch.object(assistance, 'PineClient', client), \
                    self.assertRaisesRegex(RuntimeError, 'new assistance evidence'):
                assistance.main()
            client.assert_not_called()

    def test_native_change_during_wait_refuses_existing_helper_write(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            client = Mock()
            client.query_string.return_value = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
            write = Mock()
            with patch.object(assistance, 'Path', return_value=root), \
                    patch.object(assistance, 'PineClient', return_value=client), \
                    patch.object(assistance, 'process_identity', side_effect=[(12, 34), (12, 35)]), \
                    patch.object(assistance, 'verify_peer'), \
                    patch.object(assistance.subprocess, 'run', write), \
                    self.assertRaisesRegex(RuntimeError, 'owned native changed'):
                assistance.main()
            write.assert_not_called()


if __name__ == '__main__':
    unittest.main()
