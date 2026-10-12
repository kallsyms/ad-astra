"""Malformed authored data must not become a plausible population policy."""
import struct
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from public_world_catalog import ai_objective_metadata, squad_members


def put(blob, offset, value):
    struct.pack_into('>I', blob, offset, value & 0xffffffff)


def candidates():
    blob = bytearray(512)
    put(blob, 0, len(blob))
    for field, header, cls, count in [(0x1c, 0x40, 0x808014d6, 1),
                                     (0x54, 0x80, 0x80801348, 2)]:
        put(blob, field, count)
        put(blob, field + 4, header - field - 4)
        put(blob, header - 4, 0x80800184)
        put(blob, header, count)
        put(blob, header + 4, cls)
    put(blob, 0x50, 0xabcdef01)
    for entry, payload, tag in [(0x90, 0xc4, 0x80cd0001), (0x9c, 0x154, 0x80cd0002)]:
        put(blob, entry, payload - entry)
        put(blob, entry + 4, 0x11223344)
        put(blob, entry + 8, 7)  # Unresolved metadata, never interpreted as demand.
        put(blob, payload - 4, 0x80800406)
        put(blob, payload, tag)
        put(blob, payload + 4, 12)
        put(blob, payload + 8, 0x80800906)
        put(blob, payload + 28, 0x3f800000)  # Identity quaternion.
    return blob


def objective(policies):
    blob = bytearray(512)
    root = 0x40
    selectors = [0x811c9dc5, 0x0a6effee, 0x6a06fa53]
    for field, header, cls, count in [(root + 0x44, 0xc0, 0x80800070, len(selectors)),
                                     (root + 0x4c, 0x100, 0x8080050b, len(policies))]:
        put(blob, field, count)
        put(blob, field + 4, header - field - 4)
        put(blob, header - 4, 0x80800184)
        put(blob, header, count)
        put(blob, header + 4, cls)
    for i, value in enumerate(selectors):
        put(blob, 0xd0 + i * 4, value)
    for row, selector in enumerate(policies):
        put(blob, 0x110 + row * 28 + 12, selector)
    binding = dict(key='96268dc5', index=24, config_tag='80ccae1d', descriptor_offset=root)
    return blob, binding


class PublicWorldCatalogTests(unittest.TestCase):
    def test_selector_names_do_not_create_policy_rows(self):
        metadata = ai_objective_metadata(*objective([]))
        self.assertEqual(metadata['selectors'], ['811c9dc5', '0a6effee', '6a06fa53'])
        self.assertEqual(metadata['policies'], [])
        self.assertEqual(metadata['config_tag'], '80ccae1d')

    def test_policy_row_and_selector_index_remain_distinct(self):
        metadata = ai_objective_metadata(*objective([2, 1]))
        self.assertEqual([(row['row'], row['selector'], row['name_hash'])
                          for row in metadata['policies']],
                         [(0, 2, '6a06fa53'), (1, 1, '0a6effee')])

    def test_policy_outside_selector_names_is_rejected(self):
        with self.assertRaisesRegex(ValueError, 'selector outside'):
            ai_objective_metadata(*objective([3]))

    def test_alternatives_remain_candidates_not_member_demand(self):
        rows = squad_members(candidates())
        self.assertEqual(rows, [dict(name_hash='abcdef01',
                                    alternatives=[['80cd0001', '80cd0002'], [], []])])
        self.assertNotIn('desired_member_counts', rows[0])

    def test_malformed_candidates_fail_closed(self):
        for offset, value in [(0, 1), (0x84, 0xdeadbeef), (0x90, 0x7fffffff),
                              (0xc0, 0x80800000), (0x80, 9)]:
            with self.subTest(offset=offset):
                blob = candidates()
                put(blob, offset, value)
                with self.assertRaises(ValueError):
                    squad_members(blob)


if __name__ == '__main__':
    unittest.main()
