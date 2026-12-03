"""Bounded typed initializer expansion used by the native default proof."""

from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from ps4.roi_campaign_scalar_defaults import default_writes


def operation(tag, body):
    return struct.pack("<I", tag) + body


def program(body):
    return struct.pack("<Q", len(body) + 8) + body


class NativeScalarDefaultTests(unittest.TestCase):
    def test_nested_offsets_and_stride_are_expanded(self):
        child = program(operation(0x80800073, struct.pack("<QQ", 4, 3) + b"\xff" * 4))
        nested = operation(0x80800074, struct.pack("<QQQ", 100, 2, 16))
        source = program(nested + operation(0x80800072, child))
        self.assertEqual(default_writes(source), [dict(offset=103, bytes=4), dict(offset=119, bytes=4)])

    def test_unknown_operations_and_out_of_bounds_copy_are_rejected(self):
        unknown = program(operation(0x80800075, struct.pack("<QQ", 4, 0)))
        short = program(operation(0x80800073, struct.pack("<QQ", 32, 0) + b"\0" * 4))
        for source in (unknown, short):
            with self.assertRaises(ValueError):
                default_writes(source)

    def test_trailing_or_recursive_extent_cannot_be_silently_ignored(self):
        source = program(operation(0x80800073, struct.pack("<QQ", 4, 0) + b"\0" * 4))
        with self.assertRaises(ValueError):
            default_writes(source + b"\0" * 8)


if __name__ == "__main__":
    unittest.main()
