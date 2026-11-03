import importlib.util
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import read_type122 as subject


class Native:
    def __init__(self):
        self.memory = dict(subject.SOURCE)
        self.memory.update({subject.CELLS[0]: 0x01BD1000, subject.CELLS[1]: 0x01BD2000})
        for base, tag in ((0x01BD1000, 0x80800001), (0x01BD2000, 0x80800007)):
            self.memory.update({base + offset: tag if offset == 0 else offset for offset in (0, 4, 8, 12)})
        self.calls = []

    def read_many(self, requests):
        self.calls.append(requests)
        return [self.memory[address] for _, address in requests]

    def query_string(self, kind):
        return {'uuid': subject.UUID, 'id': 'NPUB31202', 'game-version': '01.24'}[kind]

    def status(self):
        return {'status': 'running'}


class Controls(unittest.TestCase):
    def sample(self, client, process=lambda: (12, 34)):
        return subject.sample(client, process, lambda port, pid: None, (12, 34))

    def test_double_read_keeps_both_real_pointer_shapes(self):
        client = Native()
        rows = self.sample(client)
        self.assertEqual([row['cell'] for row in rows], ['018f0b84', '018f0b8c'])
        self.assertEqual([row['words'][0] for row in rows], [0x80800001, 0x80800007])
        self.assertEqual(len(client.calls), 6)

    def test_changed_source_refuses_before_type_cells(self):
        client = Native()
        client.memory[next(iter(subject.SOURCE))] ^= 1
        with self.assertRaisesRegex(RuntimeError, 'instructions differ'):
            self.sample(client)
        self.assertEqual(len(client.calls), 1)

    def test_uninitialized_cell_refuses_before_object_read(self):
        client = Native()
        client.memory[subject.CELLS[0]] = 0
        with self.assertRaisesRegex(RuntimeError, 'uninitialized'):
            self.sample(client)
        self.assertEqual(len(client.calls), 2)

    def test_pointer_change_on_reread_refuses(self):
        client = Native()
        original = client.read_many
        def read(requests):
            if len(client.calls) == 3:
                client.memory[subject.CELLS[0]] += 4
            return original(requests)
        client.read_many = read
        with self.assertRaisesRegex(RuntimeError, 'registration changed'):
            self.sample(client)

    def test_late_process_change_refuses(self):
        values = iter([(12, 34), (12, 35)])
        with self.assertRaisesRegex(RuntimeError, 'process/deadline'):
            self.sample(Native(), lambda: next(values))

    def test_occupied_output_refuses_before_dependency_loading(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            out = root / 'original.json'
            out.write_text('original')
            with patch.object(subject, 'dependencies') as dependencies:
                with self.assertRaisesRegex(RuntimeError, 'exclusive output'):
                    subject.main(['--tools', str(root), '--pid-file', str(root / 'pid'),
                                  '--pid', '12', '--start', '34', '--output', str(out)])
                dependencies.assert_not_called()
            self.assertEqual(out.read_text(), 'original')

    def test_guards_are_exact_canonical_instructions(self):
        # Independently read actual file-backed PT_LOAD bytes, not mocked constants.
        here = Path(__file__).resolve()
        repo = next(parent for parent in here.parents if (parent / 'tools').is_dir())
        path = repo / 'progress_logs/2026-10-26-visual-semantics/environment/lifetime-source106/seal_source106.py'
        spec = importlib.util.spec_from_file_location('canonical_source122', path)
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        read = module.image(repo / '.d1/ps3-capture/EBOOT.1.24.ca.elf')
        for address, word in subject.SOURCE.items():
            self.assertEqual(int.from_bytes(read(address, address + 4)[0], 'big'), word)


if __name__ == '__main__':
    unittest.main()
