#!/usr/bin/env python3
"""Small-reference lifetime and own inner-pool refusal controls; no emulator."""
from pathlib import Path
import unittest
from unittest.mock import patch

import read_material_cache022a as cache


class Memory:
    def __init__(self):
        self.data = {}

    def put(self, address, words):
        self.data.update({address + 4 * index: value for index, value in enumerate(words)})

    def read_many(self, requests):
        assert all(kind == "read32" for kind, _ in requests)
        return [self.data[address] for _, address in requests]


def fixture():
    memory = Memory()
    obj, facade, data = 0x60300010, 0x60400000, 0x60410000
    descriptor, bitmap_address = 0x60420000, 0x60430000
    # Independent normal-format vector: generation207,pool413,index4.
    handle = (207 << 23) | (413 << 13) | 4
    candidate = dict(common_cache_reference=9, common_model_handle=handle)
    memory.put(cache.REFERENCE_SERVICE + 0x30, [20])
    memory.put(cache.REFERENCE_SERVICE + 0x1034 + 8 * 8, [cache.CACHE_CELL, 0])
    memory.put(cache.CACHE_CELL, [obj])
    memory.put(obj - 16, [8, 0, 0, 0])
    memory.put(obj + 16, [facade, 0, data, 0x124, 19, 0, 0x120,
        0x124, 0xFFFFFFFF, 0, 0, 0, 413, 0, 0, 0])
    memory.put(facade, [data, 0, descriptor, 0, 0x124, 0, (18 << 16) | 19, 0])
    memory.put(descriptor, [1, 32, bitmap_address])
    memory.put(bitmap_address, [1 << 4])
    memory.put(data + 4 * 0x124, list(range(0x120 // 4)) + [207])
    return memory, candidate, dict(obj=obj, facade=facade, data=data,
        bitmap=bitmap_address, entry=data + 4 * 0x124)


class CacheChecks(unittest.TestCase):
    def observe(self, memory, candidate):
        read = cache.gear.Read(memory)
        result = {}
        words = cache.cache_entry(read, candidate, result)
        read.recheck()
        return words, result

    def test_exact_native_wrapper_type_global_signed_displacement(self):
        #00e4b4e4:lis r3,0190;00e4b4ec:lwz r3,e440(r3).
        lis_word, load_word = 0x3C600190, 0x8063E440
        displacement = (load_word & 0xFFFF) - 0x10000
        self.assertEqual(((lis_word & 0xFFFF) << 16) + displacement, 0x018FE440)
        self.assertIn('("wrapper", 0x018FE440)', Path(cache.__file__).read_text())

    def test_exact_pointer_cell_generation_and_complete_payload(self):
        memory, candidate, roots = fixture()
        words, result = self.observe(memory, candidate)
        self.assertEqual(words, list(range(72)))
        self.assertEqual(result["cache_entry"]["address"], roots["entry"])
        self.assertEqual(result["cache_pool"]["expected_handle"], candidate["common_model_handle"])

    def test_reference_zero_and_fallback_segment_refuse(self):
        for reference in (0, 21, 257):
            with self.subTest(reference=reference):
                memory, candidate, _ = fixture()
                candidate["common_cache_reference"] = reference
                with self.assertRaisesRegex(ValueError, "primary segment"):
                    self.observe(memory, candidate)

    def test_cell_prefix_capacity_generation_and_occupancy_refusals(self):
        mutations = {
            "cell": lambda m, r: m.put(cache.REFERENCE_SERVICE + 0x1034 + 64, [0x01AB69A4]),
            "prefix": lambda m, r: m.put(r["obj"] - 16, [9]),
            "capacity": lambda m, r: m.put(r["obj"] + 0x20, [20]),
            "counter_extent": lambda m, r: m.put(r["obj"] + 0x28, [0x124]),
            "generation": lambda m, r: m.put(r["entry"] + 0x120, [208]),
            "free_count": lambda m, r: m.put(r["facade"] + 24, [(17 << 16) | 19]),
            "bitmap_tail": lambda m, r: m.put(r["bitmap"], [(1 << 4) | (1 << 19)]),
            "absent_slot": lambda m, r: (m.put(r["bitmap"], [0]),
                m.put(r["facade"] + 24, [(19 << 16) | 19])),
        }
        for name, mutate in mutations.items():
            with self.subTest(name=name):
                memory, candidate, roots = fixture()
                mutate(memory, roots)
                with self.assertRaises(ValueError):
                    self.observe(memory, candidate)

    def test_own_pool_signed_generation_vector(self):
        memory, candidate, roots = fixture()
        pool_id = 0x40001234
        memory.put(roots["obj"] + 0x40, [pool_id])
        memory.put(roots["entry"] + 0x120, [12])
        candidate["common_model_handle"] = 0x80000000 | (4 << 27) | (0x1234 << 13) | 4
        self.observe(memory, candidate)

    def test_lifecycle_table_clear_is_retained_and_rechecked(self):
        memory, candidate, _ = fixture()
        read = cache.gear.Read(memory)
        cache.cache_entry(read, candidate, {})
        memory.put(cache.REFERENCE_SERVICE + 0x1034 + 64, [0])
        with self.assertRaisesRegex(ValueError, "changed"):
            read.recheck()

    def test_signed_installed_and_positive_runtime_banks(self):
        # Fixed arithmetic controls from native signed-shift expressions.
        self.assertEqual(cache.resource_bank(0x80AA9A13), 0x554)
        self.assertEqual(cache.resource_bank(0x6AFAC14F), 0x3D6)

    def test_palette_native_skips_and_exact_category(self):
        memory = Memory()
        read = cache.gear.Read(memory)
        types = dict(wrapper=7, palette=8)
        self.assertEqual(cache.palette(read, cache.ABSENT, types, {})["status"], "native_skip_absent")
        resolved = dict(resolved=0x60500000, slot_words=[0, 0x00100000, 0, 8])
        memory.put(0x60500000, [0x120, 0, 0x03000000])
        with patch.object(cache, "resource", return_value=resolved):
            item = cache.palette(read, 0x80A731EF, types, {})
            self.assertEqual(item["category"], 3)
            self.assertEqual(item["palette_handle"], 0x80A731EF)
        resolved["slot_words"][3] = 9
        with patch.object(cache, "resource", return_value=resolved):
            self.assertEqual(cache.palette(read, 1, types, {})["status"], "native_skip_other_type")


if __name__ == "__main__":
    unittest.main()
