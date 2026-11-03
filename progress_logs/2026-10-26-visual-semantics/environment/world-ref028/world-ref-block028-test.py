#!/usr/bin/env python3
"""Finite selector ordering, recovery and uncertain-write controls."""
import importlib.util
from pathlib import Path
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('block028', Path(__file__).with_name('world-ref-block028.py'))
block = importlib.util.module_from_spec(spec)
spec.loader.exec_module(block)
PAIR = {'primary_id': 'primary', 'alternate_id': 'alternate'}


class Transport:
    def __init__(self, fail=None):
        self.calls = []
        self.blocked = False
        self.deadline = None
        self.selector = 'primary'
        self.primary_period = 100
        self.fail = fail
        self.ticks = 0

    def send(self, label, action):
        self.calls.append(label)
        if label == self.fail:
            self.blocked = True
            raise RuntimeError('uncertain publication')
        if label == 'b200': self.primary_period = 200
        if label == 'restore': self.primary_period = 100
        if label.startswith('ref-'): self.selector = 'alternate' if label == 'ref-b' else 'primary'
        return {'world_id':'primary','alternate_world_id':'alternate','actual_whole_write_acknowledged':True}

    def observe(self, periods):
        allowed = periods if isinstance(periods, tuple) else (periods,)
        if self.primary_period not in allowed:
            raise RuntimeError('superseding primary interval')
        self.ticks += 10
        return dict(world_id=self.selector, interval_milliseconds=100 if self.selector == 'alternate' else self.primary_period,
                    ticks=self.ticks,two_owned_worlds_held=True)


class BlockTests(unittest.TestCase):
    def execute(self, transport, frame=lambda label: {'label':label}, observe=None):
        return block.execute_block(transport, observe or transport.observe, frame, lambda row:None, PAIR)

    def test_success_restores_reference_then_interval(self):
        transport = Transport()
        result = self.execute(transport)
        self.assertEqual(transport.calls,['capture','control100','b200','ref-a','ref-b','ref-a2','ref-restore','restore'])
        self.assertEqual([row['after']['interval_milliseconds'] for row in result['legs']],[200,100,200])
        self.assertTrue(result['reference_restored'] and result['interval_restored'])

    def test_known_b_frame_failure_performs_one_guarded_two_part_restore(self):
        transport = Transport()
        def frame(label):
            if label == 'ref-b': raise block.KnownReadOnlyFailure('image failed')
            return {'label':label}
        with self.assertRaises(block.KnownReadOnlyFailure) as raised:
            self.execute(transport,frame)
        self.assertEqual(transport.calls[-2:],['ref-restore','restore'])
        self.assertEqual(transport.calls.count('ref-restore'),1)
        self.assertTrue(raised.exception.recovery['reference_restored'])
        self.assertTrue(raised.exception.recovery['interval_restored'])

    def test_uncertain_b_does_not_compensate(self):
        transport = Transport('ref-b')
        with self.assertRaisesRegex(RuntimeError,'uncertain'):
            self.execute(transport)
        self.assertNotIn('ref-restore',transport.calls)
        self.assertNotIn('restore',transport.calls)

    def test_native_guard_refusal_does_not_compensate(self):
        transport = Transport()
        def observe(period):
            if transport.selector == 'alternate': raise RuntimeError('fresh owner/other-world guard refused')
            return transport.observe(period)
        with self.assertRaisesRegex(RuntimeError,'guard refused'):
            self.execute(transport,observe=observe)
        self.assertEqual(transport.calls[-1],'ref-b')

    def test_acknowledged_setup_pending_original100_can_restore_without_selector_write(self):
        transport = Transport()
        counter = 0
        def monotonic():
            nonlocal counter
            counter += 0.7
            return counter
        def observe(period):
            transport.primary_period = 100
            return transport.observe(period)
        with patch.object(block.time,'monotonic',side_effect=monotonic), patch.object(block.time,'sleep'):
            with self.assertRaises(block.KnownReadOnlyFailure) as raised:
                self.execute(transport,observe=observe)
        self.assertEqual(transport.calls,['capture','control100','b200','restore'])
        self.assertTrue(raised.exception.recovery['interval_restored'])


if __name__ == '__main__':
    unittest.main()
