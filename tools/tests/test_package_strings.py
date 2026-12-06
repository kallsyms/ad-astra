from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from package_strings import decode_bank, table


class PackageStringTests(unittest.TestCase):
    def test_two_part_shifted_string_and_empty_string(self):
        container = bytearray(40)
        struct.pack_into(">III", container, 0, 40, 2, 8)  # hashes at 0x20
        struct.pack_into(">II", container, 32, 0x12345678, 0x87654321)
        english = bytearray(126)
        struct.pack_into(">II", english, 36, 2, 8)  # combinations at 0x40
        struct.pack_into(">iI", english, 64, 16, 2)  # parts at 0x50 and 0x64
        struct.pack_into(">iI", english, 72, 8, 0)
        struct.pack_into(">i", english, 84, 36)
        struct.pack_into(">HHH", english, 92, 2, 2, 1)
        struct.pack_into(">i", english, 104, 18)
        struct.pack_into(">HHH", english, 112, 4, 4, 1)
        english[120:] = bytes(c - 1 for c in b"baboon")
        self.assertEqual(decode_bank(bytes(container), bytes(english)), {0x12345678: "baboon", 0x87654321: ""})
        struct.pack_into(">I", english, 36, 1)
        with self.assertRaisesRegex(ValueError, "count mismatch"):
            decode_bank(bytes(container), bytes(english))

    def test_invalid_table_does_not_silently_truncate(self):
        with self.assertRaises(ValueError):
            table(struct.pack(">Ii", 2, -100), 0, 32)
        with self.assertRaises(ValueError):
            table(struct.pack(">II", 0xffffffff, 0), 0, 32)


if __name__ == "__main__":
    unittest.main()
