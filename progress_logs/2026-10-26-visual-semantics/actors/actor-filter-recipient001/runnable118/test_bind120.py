"""Real binding entry point and changed-lifetime refusal, without PINE."""
import json
from pathlib import Path
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

import bind120


class Client:
    def query_string(self, name):
        return {'uuid': 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a',
                'id': 'NPUB31202', 'game-version': '01.24'}[name]

    def read(self, operation, address):
        if (operation, address) != ('read32', 0x01ABC8AC):
            raise AssertionError('unexpected binding read')
        return 0x30000000

    def read_many(self, requests):
        if requests != [('read32', 0x30000090), ('read32', 0x30000094), ('read32', 0x30000098)]:
            raise AssertionError('original Current tuple layout changed')
        return [32, 0x811C9DC5, 32]


class Controls(unittest.TestCase):
    def modules(self, process):
        return {'rpcs3ctl': types.SimpleNamespace(PineClient=lambda port: Client()),
                'rpcs3_assist_probe': types.SimpleNamespace(process_identity=process,
                    player_snapshot=lambda client, expected=None: ({}, 0x70000001)),
                'rpcs3_transition_state': types.SimpleNamespace(verify_peer=lambda port, pid: None),
                'read_lair_player_reference': types.SimpleNamespace(
                    read_player_candidates=lambda client, owner, character: {'guardian': owner, 'character': character})}

    def test_real_main_produces_executable_original_shape_binding(self):
        with tempfile.TemporaryDirectory() as temporary:
            path = Path(temporary) / 'binding.json'
            with patch.dict(sys.modules, self.modules(lambda: (123, 456))):
                self.assertEqual(bind120.main(['--output', str(path)]), 0)
            value = json.loads(path.read_text())
            self.assertEqual(value['native']['character'], '2000000011f35ec8')
            self.assertEqual(value['native']['current_index'], 32)
            self.assertEqual(value['native']['guardian'], 0x70000001)

    def test_changed_process_never_exports_binding(self):
        lifetimes = iter(((123, 456), (123, 457)))
        with tempfile.TemporaryDirectory() as temporary:
            path = Path(temporary) / 'binding.json'
            with patch.dict(sys.modules, self.modules(lambda: next(lifetimes))):
                with self.assertRaisesRegex(RuntimeError, 'lifetime'):
                    bind120.main(['--output', str(path)])
            self.assertFalse(path.exists())


if __name__ == '__main__':
    unittest.main()
