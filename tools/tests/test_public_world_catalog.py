"""Malformed authored data must not become a plausible population policy."""
import struct
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from public_world_catalog import squad_members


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


class PublicWorldCatalogTests(unittest.TestCase):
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
