#!/usr/bin/env python3
"""Recorded native binding, application and late-refusal controls."""
import copy
import importlib.util
import json
from pathlib import Path
import struct
from types import SimpleNamespace
import unittest
from unittest.mock import patch

ROOT = Path(__file__).parent
spec = importlib.util.spec_from_file_location('reader023', ROOT / 'world-clock-reader023.py')
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


class Memory:
    def __init__(self, cells):
        self.cells = {(kind, address): value for kind, address, value in cells}

    def read(self, kind, address):
        return self.cells[kind, address]

    def read_many(self, requests):
        return [self.read(kind, address) for kind, address in requests]


class BindingTests(unittest.TestCase):
    def setUp(self):
        fixture = json.loads((ROOT / 'native-world-fixture023.json').read_text())
        self.raw = fixture['raw']
        self.raw['process'] = tuple(self.raw['process'])
        self.memory = Memory(fixture['cells'])
        self.resource = self.raw['generic_resource_candidate']
        self.world = self.resource['candidate_recipient']
        self.predicate = self.raw['world_discovery']['candidate']['predicate_object'] + 0x128

        def select(catalog, family, index, schema):
            rows = [row for row in catalog['sensors'] if row['variant'] == family and row['index'] == index]
            assert len(rows) == 1 and rows[0]['auth_schema'] == schema
            return rows[0]

        def resolve(client, handle):
            if handle != self.resource['handle']:
                raise RuntimeError('full world resource generation changed')
            return self.world

        self.summary = SimpleNamespace(select_sensor=select, resolve=resolve)
        self.discover_patch = patch.object(reader, 'discover', side_effect=lambda client, phase: copy.deepcopy(self.raw))
        self.summary_patch = patch.object(reader, 'load_summary', return_value=self.summary)
        self.discover_patch.start()
        self.summary_patch.start()
        self.addCleanup(self.discover_patch.stop)
        self.addCleanup(self.summary_patch.stop)

    def test_recorded_binding_survives_json_and_permitted_interval_changes(self):
        first, binding = reader.qualified_sample(self.memory)
        self.assertEqual(first['interval_milliseconds'], 100)
        binding = json.loads(json.dumps(binding))
        for period in (200, 100, 50, 100):
            self.memory.cells['read32', self.world + 0x14] = int.from_bytes(struct.pack('>f', period), 'big')
            self.raw['ticks'] += 10
            sample, same = reader.qualified_sample(self.memory, binding)
            self.assertEqual(sample['interval_milliseconds'], period)
            self.assertEqual(same, binding)

    def test_false_predicate_refuses_without_adoption(self):
        self.memory.cells['read16', self.predicate] &= ~0x20
        with self.assertRaises(reader.ObservationRefused) as raised:
            reader.qualified_sample(self.memory)
        self.assertIn('predicate is false', str(raised.exception))
        json.dumps(raised.exception.partial)

    def test_late_predicate_change_retains_native_partial(self):
        original = self.memory.read
        count = 0

        def read(kind, address):
            nonlocal count
            if kind == 'read16' and address == self.predicate:
                count += 1
                if count == 2:
                    return original(kind, address) & ~0x20
            return original(kind, address)

        self.memory.read = read
        with self.assertRaises(reader.ObservationRefused) as raised:
            reader.qualified_sample(self.memory)
        self.assertEqual(raised.exception.partial['interval_milliseconds'], 100)
        self.assertIn('final sample bracket', str(raised.exception))

    def test_superseding_f15_world_refuses(self):
        self.memory.cells['read64', self.raw['ticks_address'] + 8] ^= 1
        with self.assertRaises(reader.ObservationRefused) as raised:
            reader.qualified_sample(self.memory)
        self.assertIn('F15 changed world', str(raised.exception))

    def test_held_statistic_and_resource_generation_refuse(self):
        _, binding = reader.qualified_sample(self.memory)
        self.raw['definition']['statistics'][0] += 1
        with self.assertRaises(reader.ObservationRefused):
            reader.qualified_sample(self.memory, binding)
        self.raw['definition']['statistics'][0] -= 1
        self.memory.cells['read32', self.resource['generation_address']] += 1
        with self.assertRaises(reader.ObservationRefused):
            reader.qualified_sample(self.memory, binding)

    def test_unplanned_interval_and_different_predicate_code_refuse(self):
        self.memory.cells['read32', self.world + 0x14] = int.from_bytes(struct.pack('>f', 177), 'big')
        with self.assertRaises(reader.ObservationRefused):
            reader.qualified_sample(self.memory)
        self.memory.cells['read32', self.world + 0x14] = 0x42C80000
        self.raw['world_discovery']['candidate']['predicate_first_16_words'][0] ^= 1
        with self.assertRaises(reader.ObservationRefused):
            reader.qualified_sample(self.memory)


if __name__ == '__main__':
    unittest.main()
