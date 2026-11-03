"""Finite type6 payload, source and lifetime controls; no live peer."""
import json
from pathlib import Path
import struct
import sys
import tempfile
import unittest
from unittest import mock

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE), str(HERE.parent / 'remote-light006')]
import read_details569 as reader
import read_details484 as previous
from test_profile486 import Memory as BaseMemory

SOURCE_PATH = HERE.parents[1] / 'presentation/P27-kind6-provider031.json'
SOURCE = json.loads(SOURCE_PATH.read_text())
ACCOUNT = 0x400000001ABAD13F
TARGET = 0x2000000021F35EC8


class Memory(BaseMemory):
    def __init__(self, mode='normal'):
        super().__init__('normal')
        self.mode = mode
        self.details_reads = 0
        self.link = self.manager + 0x40A0 + 0x10000
        self.details = self.manager + 0x40A0 + 0x20000
        descriptor = self.manager + 0x49398 + 6 * 0x60
        self.put(descriptor, struct.pack('>4I', 0x10000, 1, 16, 0x808018DC))
        self.put(descriptor + 16, struct.pack('>4I', 0x20000, 1, 1000, 0x8080188A))
        self.put(self.link, struct.pack('>2Q', ACCOUNT, TARGET))
        self.put(self.details, bytes(1000))
        self.put(self.details, struct.pack('>2Q', TARGET, ACCOUNT))
        self.put(self.details + 18, 'CONTROL'.encode('utf-16-be'))
        for span in SOURCE['spans']:
            self.put(int(span['start'], 16), bytes.fromhex(span['raw_hex']))
        if mode == 'missing-link':
            self.put(self.link, bytes(8))
        elif mode == 'foreign-target':
            self.put(self.link + 8, struct.pack('>Q', TARGET + 1))
        elif mode == 'missing-details':
            self.put(self.details, bytes(8))
        elif mode == 'duplicate-member':
            self.put(self.details + 56, struct.pack('>Q', ACCOUNT))
        elif mode == 'wrong-source':
            span = SOURCE['spans'][0]
            self.put(int(span['start'], 16), bytes(4))

    def read_many(self, requests):
        values = super().read_many(requests)
        if len(requests) == 250 and requests[0] == ('read32', self.details):
            self.details_reads += 1
            if self.mode == 'late-target' and self.details_reads == 2:
                self.put(self.link + 8, struct.pack('>Q', TARGET + 1))
            elif self.mode == 'late-name' and self.details_reads == 2:
                self.put(self.details + 18, 'CHANGED'.encode('utf-16-be'))
        return values


class Controls(unittest.TestCase):
    def test_exact_link_and_single_requested_member(self):
        result = reader.observe(Memory(), SOURCE, lambda: None, ACCOUNT, TARGET)
        self.assertEqual(result['status'], 'observed')
        self.assertEqual(result['native']['members'], [dict(index=0, account_key=f'{ACCOUNT:016x}', name='CONTROL')])
        self.assertLess(result['guest_read_bytes'], 32768)

    def test_missing_foreign_duplicate_source_and_late_payload_refuse(self):
        for mode in ['missing-link', 'foreign-target', 'missing-details', 'duplicate-member', 'wrong-source', 'late-target', 'late-name']:
            with self.subTest(mode=mode), self.assertRaises(RuntimeError):
                reader.observe(Memory(mode), SOURCE, lambda: None, ACCOUNT, TARGET)

    def test_wrong_initial_owner_reads_nothing(self):
        memory = Memory()

        def owner():
            raise RuntimeError('owner changed')

        with self.assertRaisesRegex(RuntimeError, 'owner'):
            reader.observe(memory, SOURCE, owner, ACCOUNT, TARGET)
        self.assertEqual(memory.calls, 0)

    def test_previous_reader_misses_late_payload_window(self):
        for mode in ['late-target', 'late-name']:
            with self.subTest(mode=mode):
                old = previous.observe(Memory(mode), SOURCE, lambda: None, ACCOUNT, TARGET)
                self.assertEqual(old['status'], 'observed')
                with self.assertRaises(RuntimeError):
                    reader.observe(Memory(mode), SOURCE, lambda: None, ACCOUNT, TARGET)

    def test_late_owner_refuses(self):
        calls = []
        def owner():
            calls.append(True)
            if len(calls) == 2:
                raise RuntimeError('owner changed')
        with self.assertRaisesRegex(RuntimeError, 'owner'):
            reader.observe(Memory(), SOURCE, owner, ACCOUNT, TARGET)

    def test_actual_main_output_refusal_precedes_peer_import(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / 'existing.json'
            path.write_text('preserve\n')
            for output, error in [(path, FileExistsError), (Path(directory) / 'absent/output.json', FileNotFoundError)]:
                argv = [
                    'read_details569.py', '--pid', '1', '--start-ticks', '1',
                    '--account-key', f'{ACCOUNT:016x}', '--target-key', f'{TARGET:016x}',
                    '--source', str(SOURCE_PATH), '--source-sha256', reader.SOURCE_SHA256,
                    '--output', str(output),
                ]
                with self.subTest(output=str(output)), mock.patch.object(sys, 'argv', argv), mock.patch.object(reader.cache, 'Reader') as native_reader:
                    with self.assertRaises(error):
                        reader.main()
                    native_reader.assert_not_called()
            self.assertEqual(path.read_text(), 'preserve\n')


if __name__ == '__main__':
    unittest.main()
