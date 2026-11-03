#!/usr/bin/env python3
"""Small independent controls for bounded typed-world discovery."""
import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location('reader019', Path(__file__).with_name('world-clock-reader019.py'))
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


class Memory:
    def __init__(self):
        self.values = {}
        self.reads = []

    def read(self, kind, address):
        self.reads.append((kind, address))
        return self.values[kind, address]

    def read_many(self, requests):
        return [self.read(kind, address) for kind, address in requests]


def fixture():
    memory = Memory()
    entry = 0x60010000 + 31 * 0x640
    for address, value in {
        0x01A20BF0: 0x60000000, 0x01A20C00: 32,
        0x60000000: 0x60010000, 0x60000008: 0x60001000, 0x60000010: 0x640,
        0x60001008: 0x60002000, 0x60002000: 0x80000000,
        entry + 4: 0x60100000, 0x60100000: 0x01300000,
        0x0130000C: 0x01850000, 0x01850000: 0x00123400,
    }.items():
        memory.values['read32', address] = value
    memory.values['read64', entry + 0x638] = 0x1122334455667788
    for index in range(16):
        memory.values['read32', 0x00123400 + 4 * index] = 0x60000000 + index
    return memory, entry


class DiscoveryTests(unittest.TestCase):
    def test_lsb_active_bit31_and_two_stage_virtual_edge(self):
        memory, entry = fixture()
        result = reader.world_candidates(memory, 0x1122334455667788)
        candidate = result['candidate']
        self.assertEqual((candidate['index'], candidate['entry']), (31, entry))
        self.assertEqual((candidate['predicate_object'], candidate['predicate_vtable'],
                          candidate['predicate_opd'], candidate['predicate_ea']),
                         (0x60100000, 0x01300000, 0x01850000, 0x00123400))
        self.assertFalse(result['adopted'])
        self.assertNotIn(('read32', 0x01300000), memory.reads)

    def test_changed_registry_tail_refuses(self):
        memory, _ = fixture()
        original = memory.read
        count = 0

        def changing(kind, address):
            nonlocal count
            if address == reader.WORLD_REGISTRY:
                count += 1
                if count == 2:
                    return 0x60000040
            return original(kind, address)

        memory.read = changing
        with self.assertRaisesRegex(RuntimeError, 'registry changed'):
            reader.world_candidates(memory, 0x1122334455667788)

    def test_capacity_and_wrong_world_refused(self):
        memory, _ = fixture()
        memory.values['read32', reader.WORLD_REGISTRY + 0x10] = 65
        with self.assertRaisesRegex(RuntimeError, 'capacity'):
            reader.world_candidates(memory, 0x1122334455667788)
        memory, _ = fixture()
        with self.assertRaisesRegex(RuntimeError, 'lacks one'):
            reader.world_candidates(memory, 0x8877665544332211)

    def test_fresh_extended_handle_uses_current_descriptor(self):
        memory = Memory()
        descriptor = [0] * 13
        descriptor[2], descriptor[6], descriptor[7] = 0x60200000, 0x100, 0x20
        descriptor[8], descriptor[12] = 0xFF, 0x40000077
        for index, value in enumerate(descriptor):
            memory.values['read32', reader.WORLD_RESOURCE + 4 * index] = value
        memory.values['read32', 0x602004E0] = 5
        resolved = []

        def resolve(client, handle):
            self.assertIs(client, memory)
            resolved.append(handle)
            return 0x60300000

        result = reader.resource_for_index(memory, 31, resolve)
        self.assertEqual(resolved, [0xA80EE01F])
        self.assertEqual(result['candidate_recipient'], 0x60300000)
        self.assertFalse(result['adopted'])


if __name__ == '__main__':
    unittest.main()
