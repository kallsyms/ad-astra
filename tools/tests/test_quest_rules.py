import struct
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from analyze_quest_rules import decode_package


def row():
    # Synthetic definition with independently placed reward and quest blocks.
    data = bytearray(0xe0)
    def word(offset, value):
        struct.pack_into('>I', data, offset, value)
    word(0, len(data)); word(0x30, 123)
    word(0x2c, 0x84); word(0xac, 0x80801908); word(0xb0, 2)
    for i, (kind, amount) in enumerate([(0x318, 2500), (0x31c, 50)] + [(0xffff, 0)]*4):
        # Extend the buffer to include all six fixed slots.
        if 0xb4+8*i+8 > len(data):
            data.extend(bytes(8))
        word(0xb4+8*i, kind << 16); word(0xb8+8*i, amount)
    word(0, len(data))
    word(0x1c, 0x34); word(0x4c, 0x808019e0); word(0x50, 2); word(0x54, 0x1c)
    word(0x6c, 0x80800184); word(0x70, 2); word(0x74, 0x80801a1b)
    word(0x80, 100); word(0x84, 0x172c0000)
    word(0x88, 200); word(0x8c, 0x172d0000)
    return data


class QuestRulesTest(unittest.TestCase):
    def test_order_and_reward_amounts(self):
        d = decode_package(row())
        self.assertEqual(d['steps'], [dict(order=100, raw_kind=0x972c), dict(order=200, raw_kind=0x972d)])
        self.assertEqual(d['rewards'], [dict(raw_kind=0x8318, amount=2500), dict(raw_kind=0x831c, amount=50)])

    def test_truncated_rows_rejected(self):
        d = row()
        for n in range(len(d)):
            with self.assertRaises(ValueError):
                decode_package(d[:n])

    def test_corrupt_relative_pointer_rejected(self):
        d = row(); struct.pack_into('>I', d, 0x2c, 0xfffffff0)
        with self.assertRaises(ValueError): decode_package(d)

    def test_counts_and_order_rejected(self):
        for offset, value in [(0xb0, 7), (0x70, 3), (0x88, 99), (0x8c, 0x172c0000)]:
            d = row(); struct.pack_into('>I', d, offset, value)
            with self.assertRaises(ValueError): decode_package(d)


if __name__ == '__main__':
    unittest.main()
