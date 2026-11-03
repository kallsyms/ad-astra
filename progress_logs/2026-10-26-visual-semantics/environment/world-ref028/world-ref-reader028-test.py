#!/usr/bin/env python3
"""Two-world wrapper controls; the unchanged native reader keeps its own fixtures."""
import copy
import importlib.util
from pathlib import Path
import struct
import unittest
from unittest.mock import patch

ROOT = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('pair028', ROOT / 'world-ref-reader028.py')
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


class TwoWorldFixture:
    def __init__(self):
        self.selector = 123
        self.period = {123: 100, 124: 100}
        self.predicate = {123: 0x20, 124: 0x20}
        self.generation = {123: 1, 124: 1}
        self.ticks = 1000
        self.header = {'registry': 0x01A20BF0, 'capacity': 2, 'active_words': [3]}
        self.original = {'process': [1, 2], 'metadata': ['NPUB31202', '01.24', reader.base.UUID],
                         'ticks_address': 0x10000, 'current': 56, 'actor_owner': 99, 'phase': 7,
                         'definition': {'held_statistics': [0]}}

    def discovery(self, client, world):
        index = world - 123
        return {'header': copy.deepcopy(self.header), 'candidate': {
            'index': index, 'entry': 0x40000 + index * 0x1000, 'world_id': f'{world:016x}',
            'predicate_object': 0x20000 + index * 0x1000, 'predicate_ea': 0x00272C1C,
            'predicate_first_16_words': [0xA0630128, 0x546306B4, 0x7C630034, 0x5463DFFE, 0x68630001, 0x4E800020]},
            'adopted': False, 'reason': 'fixture source graph'}

    def resource(self, client, index, resolve):
        return {'generation_word': self.generation[index + 123], 'candidate_recipient': 0x30000 + index * 0x1000}

    def binding(self, world):
        resource = self.resource(self, world - 123, None)
        return dict(copy.deepcopy(self.original), world_id=f'{world:016x}',
                    world_registry=self.discovery(self, world), generic_resource=resource,
                    native_world=resource['candidate_recipient'], native_unknown00=1)

    def qualified(self, client, binding=None):
        world = self.selector
        if binding is not None and binding != self.binding(world):
            raise reader.base.ObservationRefused('same native binding changed', {'actual_world': world})
        if binding is None and self.period[world] != 100:
            raise reader.base.ObservationRefused('initial100 required', {})
        self.ticks += 10
        return dict(world_id=f'{world:016x}', ticks=self.ticks, interval_milliseconds=self.period[world],
                    current=56, phase=7, adopted=True), self.binding(world)

    def read(self, kind, address):
        if kind == 'read64' and address == 0x10008:
            return self.selector
        for world in (123, 124):
            offset = (world - 123) * 0x1000
            if (kind, address) == ('read16', 0x20128 + offset): return self.predicate[world]
            if (kind, address) == ('read8', 0x30010 + offset): return 1
            if (kind, address) == ('read32', 0x30014 + offset):
                return int.from_bytes(struct.pack('>f', self.period[world]), 'big')
        raise AssertionError((kind, address))

    def read_many(self, requests):
        return [self.read(*request) for request in requests]


class PairTests(unittest.TestCase):
    def setUp(self):
        self.memory = TwoWorldFixture()
        for name, value in (('world_candidates', self.memory.discovery),
                            ('resource_for_index', self.memory.resource),
                            ('qualified_sample', self.memory.qualified),
                            ('load_summary', lambda: type('Summary', (), {'resolve': None})())):
            context = patch.object(reader.base, name, side_effect=value)
            context.start()
            self.addCleanup(context.stop)

    def test_pair_qualification_does_not_change_f15_then_three_selectors(self):
        pair = reader.qualify_pair(self.memory, f'{124:016x}')
        self.assertEqual(self.memory.selector, 123)
        self.memory.period[123] = 200
        for world, period in ((123, 200), (124, 100), (123, 200)):
            self.memory.selector = world
            sample = reader.observe(self.memory, pair, 200)
            self.assertEqual(sample['interval_milliseconds'], period)
            self.assertTrue(sample['two_owned_worlds_held'])

    def test_foreign_selector_refuses(self):
        pair = reader.qualify_pair(self.memory, f'{124:016x}')
        self.memory.selector = 125
        with self.assertRaises(reader.base.ObservationRefused):
            reader.observe(self.memory, pair, 100)

    def test_unselected_other_world_generation_change_refuses(self):
        pair = reader.qualify_pair(self.memory, f'{124:016x}')
        self.memory.generation[124] += 1
        with self.assertRaises(reader.base.ObservationRefused):
            reader.observe(self.memory, pair, 100)

    def test_other_world_ineligible_refuses_before_adoption(self):
        self.memory.predicate[124] = 0
        with self.assertRaises(reader.base.ObservationRefused):
            reader.qualify_pair(self.memory, f'{124:016x}')
        self.assertEqual(self.memory.selector, 123)


if __name__ == '__main__':
    unittest.main()
