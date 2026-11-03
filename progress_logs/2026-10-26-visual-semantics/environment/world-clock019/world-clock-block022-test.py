#!/usr/bin/env python3
"""Finite sequence and known/uncertain-failure restoration controls."""
import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location('block022', Path(__file__).with_name('world-clock-block022.py'))
block = importlib.util.module_from_spec(spec)
spec.loader.exec_module(block)


class Transport:
    def __init__(self, fail=None):
        self.current = 100.0
        self.calls = []
        self.blocked = False
        self.deadline = None
        self.fail = fail

    def send(self, label, action):
        self.calls.append(label)
        if label == self.fail:
            self.blocked = True
            raise RuntimeError('uncertain transport')
        self.current = {'b200': 200.0, 'c50': 50.0}.get(label, 100.0)
        return {'world_id': 'same-world', 'actual_whole_write_acknowledged': True}


class SequenceTests(unittest.TestCase):
    def fixture(self, transport, refusal=False):
        tick = 0

        def observe():
            nonlocal tick
            tick += 10
            if refusal and transport.calls[-1] == 'b200':
                raise block.NativeAuthorityChanged('owned world source changed')
            return dict(ticks=tick, interval_milliseconds=transport.current, world_id='same-world')
        return observe

    def test_success_has_five_legs_and_one_restore(self):
        transport = Transport()
        result = block.execute_block(transport, self.fixture(transport), lambda label: {'label': label}, lambda row: None)
        self.assertEqual(transport.calls, ['capture', 'control100', 'b200', 'a2100', 'c50', 'a3100', 'restore'])
        self.assertEqual(len(result['legs']), 5)
        self.assertTrue(result['interval_restored'])

    def test_known_image_failure_attempts_one_guarded_restore(self):
        transport = Transport()

        def frame(label):
            if label == 'b200':
                raise block.KnownReadOnlyFailure('frame acquisition failed')
            return {'label': label}
        with self.assertRaises(block.KnownReadOnlyFailure) as raised:
            block.execute_block(transport, self.fixture(transport), frame, lambda row: None)
        self.assertEqual(transport.calls, ['capture', 'control100', 'b200', 'restore'])
        self.assertTrue(raised.exception.recovery['interval_restored'])

    def test_uncertain_publication_has_no_compensation(self):
        transport = Transport(fail='b200')
        with self.assertRaisesRegex(RuntimeError, 'uncertain'):
            block.execute_block(transport, self.fixture(transport), lambda label: label, lambda row: None)
        self.assertEqual(transport.calls, ['capture', 'control100', 'b200'])

    def test_fresh_native_guard_refusal_has_no_compensation(self):
        transport = Transport()
        with self.assertRaises(block.NativeAuthorityChanged):
            block.execute_block(transport, self.fixture(transport, refusal=True), lambda label: label, lambda row: None)
        self.assertEqual(transport.calls, ['capture', 'control100', 'b200'])


if __name__ == '__main__':
    unittest.main()
