"""Independent fake-memory checks for the bounded scaling/override guards."""

import struct
import unittest

from read_attack_scaling_source import GuardedReads, read_overrides, resource_bank


class Memory:
    def __init__(self, rows=()):
        self.words = {
            0x01897C80: 0x01ACC268, 0x01ACC268: 0x013ECA48,
            0x013ECA64: 0x0185D558, 0x0185D558: 0x0057C174,
            0x01ACC260: 0x30000000, 0x30000000: len(rows),
            0x018F0B94: 0x018F1000, 0x018F1000: 0x12345678,
        }
        for index, row in enumerate(rows):
            for offset, word in enumerate(row):
                self.words[0x30000004 + index * 24 + offset * 4] = word

    def read_many(self, requests):
        return [self.words[address] for operation, address in requests
                if operation == "read32"]


def row(key, value, kind=0x12345678):
    word = struct.unpack(">I", struct.pack(">f", value))[0]
    return [key, kind, word, 0, 0, 0]


class ScalingGuardTests(unittest.TestCase):
    def test_signed_asset_banks_are_not_low_ten_bits(self):
        self.assertEqual([resource_bank(value) for value in
                          (0x8080206F, 0x80A58000, 0x80B1A005)],
                         [1025, 1324, 1421])

    def test_absence_and_nonfloat_use_exact_native_defaults(self):
        memory = Memory([row(0xF958F59E, 99, kind=0)])
        read = GuardedReads(memory)
        result = read_overrides(read)
        self.assertEqual(result["overrides"]["f958f59e"]["effective_value"], 0)
        self.assertFalse(result["overrides"]["f958f59e"]["used_as_float"])
        self.assertEqual(result["overrides"]["0dfed454"]["effective_value"], -10)
        read.recheck()

    def test_last_matching_record_wins(self):
        read = GuardedReads(Memory([row(0xF958F59E, 50), row(0xF958F59E, 0)]))
        self.assertEqual(read_overrides(read)["overrides"]["f958f59e"]["effective_value"], 0)
        with self.assertRaisesRegex(RuntimeError, "reviewed sensitivity"):
            read_overrides(GuardedReads(Memory([
                row(0xF958F59E, 0), row(0xF958F59E, 50)])))

    def test_selected_value_or_absence_key_change_is_refused(self):
        for offset in (0, 8):
            memory = Memory([row(0xF958F59E, 0)])
            read = GuardedReads(memory)
            read_overrides(read)
            memory.words[0x30000004 + offset] ^= 1
            with self.assertRaisesRegex(RuntimeError, "changed during read"):
                read.recheck()

    def test_unknown_receiver_count_and_read_budget_refuse(self):
        for address, value in ((0x01897C80, 0), (0x30000000, 251)):
            memory = Memory()
            memory.words[address] = value
            with self.assertRaises(RuntimeError):
                read_overrides(GuardedReads(memory))
        with self.assertRaisesRegex(RuntimeError, "32 KiB"):
            GuardedReads(Memory()).words(0x30000000, 8193)


if __name__ == "__main__":
    unittest.main()
