from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_carry_observe import read_attachment_parent


class ParentMemory:
    """Independent entity/player layout for attachment lifetime guard checks."""

    def __init__(self):
        self.entity_table = 0x60100000
        self.mapping = 0x30100000
        self.players = 0x60200000
        self.object_handle = 0x08FB8009
        self.parent_handle = 0x07FB800B
        self.object_address = self.entity_table + 9 * 0xC0
        self.parent_address = self.entity_table + 11 * 0xC0
        self.words = {
            0x01A1D9E8: self.entity_table,
            0x01A1D9EC: 0xC0,
            0x01A1D714: self.mapping,
            0x01A1D728: self.players,
            0x01A1D72C: 0x1B0,
            self.object_address + 0x0C: self.object_handle,
            self.object_address + 0x2C: self.parent_handle,
            self.parent_address + 0x0C: self.parent_handle,
            self.players + 0x18: 0x2000000011F35EC8,
        }
        for index in range(20):
            self.words[self.mapping + 8 + index * 4] = 0xFFFFFFFF
        self.words[self.mapping + 8] = self.parent_handle
        self.change_parent_after_key = False

    def read(self, kind, address):
        value = self.words[address]
        if kind == 'read64' and self.change_parent_after_key:
            self.words[self.object_address + 0x2C] = 0xFFFFFFFF
        return value

    def read_many(self, requests):
        return [self.read(kind, address) for kind, address in requests]

    def observe(self):
        return read_attachment_parent(self, self.object_address, self.object_handle)


class CarryParentTests(unittest.TestCase):
    def test_exact_character_key_preserves_all_64_bits(self):
        self.assertEqual(ParentMemory().observe(), {
            'parent_handle': '07fb800b', 'has_parent': True,
            'parent_character_key': '2000000011f35ec8', 'parent_player_index': 0,
        })

    def test_detached_and_nonplayer_parents_are_distinct(self):
        memory = ParentMemory()
        memory.words[memory.object_address + 0x2C] = 0xFFFFFFFF
        self.assertEqual(memory.observe(), {
            'parent_handle': 'ffffffff', 'has_parent': False, 'parent_character_key': None,
        })
        memory.words[memory.object_address + 0x2C] = memory.parent_handle
        memory.words[memory.mapping + 8] = 0xFFFFFFFF
        self.assertEqual(memory.observe(), {
            'parent_handle': '07fb800b', 'has_parent': True, 'parent_character_key': None,
        })

    def test_duplicate_mapping_is_rejected(self):
        memory = ParentMemory()
        memory.words[memory.mapping + 12] = memory.parent_handle
        with self.assertRaisesRegex(RuntimeError, 'ambiguous player mapping'):
            memory.observe()

    def test_stale_parent_generation_is_rejected(self):
        memory = ParentMemory()
        memory.words[memory.parent_address + 0x0C] ^= 1 << 16
        with self.assertRaisesRegex(RuntimeError, 'parent generation changed'):
            memory.observe()

    def test_drop_during_read_is_rejected(self):
        memory = ParentMemory()
        memory.change_parent_after_key = True
        with self.assertRaisesRegex(RuntimeError, 'lifetime changed'):
            memory.observe()
