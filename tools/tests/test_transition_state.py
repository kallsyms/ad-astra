import sys
from pathlib import Path
import unittest
from unittest.mock import MagicMock, patch
from types import SimpleNamespace
import struct

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_transition_state as sample


class FakeClient:
    def __init__(self):
        self.uuid = sample.UUID
        self.state = 'running'
        self.pointer = 0x30000000
        self.batches = 0
        self.changed = False
        self.memory_reads = 0

    def query_string(self, name):
        assert name == 'uuid'
        return self.uuid

    def status(self):
        return {'status': self.state}

    def read(self, kind, address):
        assert (kind, address) == ('read32', sample.CONTROLLER_POINTER)
        self.memory_reads += 1
        return self.pointer

    def read_many(self, requests):
        self.batches += 1
        self.memory_reads += 1
        values = {
            sample.LATCH + 2: 0xffff,
            sample.LATCH + 0x40: 0x76,
            sample.DIAGNOSTIC + 8: 36,
            sample.DIAGNOSTIC + 12: 0x41,
            self.pointer + 0x118: 36,
            self.pointer + 0x128: 25,
            self.pointer + 0x12c: 0xffffffff,
        }
        out = [values.get(address, 0) for _, address in requests]
        if self.changed and self.batches == 2:
            out[3] = 1  # Concurrent latch update; report unstable, not a false coherent state.
        return out


class TransitionStateTests(unittest.TestCase):
    def test_signed_errors_and_bounded_fields(self):
        result = sample.read_snapshot(FakeClient())
        self.assertTrue(result['stable'])
        self.assertEqual(result['pending_error'], -1)
        self.assertEqual(result['latch_error'], -1)
        self.assertEqual(result['latch_previous_error'], 0x76)
        self.assertEqual(result['diagnostic_error'], 0x41)
        self.assertEqual(result['current_stage'], 36)
        self.assertEqual(result['pending_stage'], 25)

    def test_reject_wrong_executable_before_memory(self):
        client = FakeClient()
        client.uuid = 'wrong'
        with self.assertRaisesRegex(RuntimeError, 'UUID'):
            sample.read_snapshot(client)
        self.assertEqual(client.memory_reads, 0)

    def test_shutdown_and_invalid_pointer(self):
        client = FakeClient()
        client.state = 'shutdown'
        with self.assertRaises(RuntimeError):
            sample.read_snapshot(client)
        self.assertEqual(client.memory_reads, 0)
        client.state = 'running'
        client.pointer = 0xffffffff
        with self.assertRaisesRegex(RuntimeError, 'pointer'):
            sample.read_snapshot(client)
        self.assertEqual(client.batches, 0)

    def test_null_controller_keeps_global_diagnostic(self):
        client = FakeClient()
        client.pointer = 0
        result = sample.read_snapshot(client)
        self.assertNotIn('current_stage', result)
        self.assertEqual(result['diagnostic_error'], 0x41)

    def test_concurrent_update_marked_unstable(self):
        client = FakeClient()
        client.changed = True
        self.assertFalse(sample.read_snapshot(client)['stable'])

    def test_pid_scope_rejects_wrong_socket_owner(self):
        connection = MagicMock()
        connection.__enter__.return_value = connection
        connection.getsockopt.return_value = struct.pack('3i', 123, 0, 0)
        helper = SimpleNamespace(ipc_socket_path=lambda port: '/tmp/owned.sock')
        with patch.dict(sys.modules, {'rpcs3ctl': helper}), patch.object(sample.sys, 'platform', 'linux'), patch.object(sample.socket, 'SO_PEERCRED', 17, create=True), patch.object(sample.socket, 'socket', return_value=connection):
            sample.verify_peer(28012, 123)
            with self.assertRaisesRegex(RuntimeError, 'differs'):
                sample.verify_peer(28012, 456)

    def test_executable_change_during_sample(self):
        client = FakeClient()
        calls = iter([sample.UUID, 'changed'])
        client.query_string = lambda name: next(calls)
        with self.assertRaisesRegex(RuntimeError, 'lifecycle'):
            sample.read_snapshot(client)

    def test_paused_is_readable_without_resume(self):
        client = FakeClient()
        client.state = 'paused'
        self.assertEqual(sample.read_snapshot(client)['emulator_status'], 'paused')


if __name__ == '__main__':
    unittest.main()
