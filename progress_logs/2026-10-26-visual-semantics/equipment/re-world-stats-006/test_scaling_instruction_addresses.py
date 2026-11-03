"""Derive guard addresses from exact pristine PPC words, including signed D."""

import hashlib
import os
from pathlib import Path
import struct
import unittest


def signed16(word):
    value = word & 0xFFFF
    return value - 0x10000 if value & 0x8000 else value


class InstructionAddressTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        path = Path(os.environ.get("SCALING_PRISTINE_ELF", ".d1/ps3-capture/EBOOT.1.24.ca.elf"))
        cls.elf = path.read_bytes()
        if hashlib.sha256(cls.elf).hexdigest() != (
                "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"):
            raise RuntimeError("exact pristine ELF required")

    def word(self, address, expected):
        word = struct.unpack_from(">I", self.elf, address - 0x10000)[0]
        self.assertEqual(word, expected, f"instruction/data at {address:08x}")
        return word

    def lis(self, address, expected, register):
        word = self.word(address, expected)
        self.assertEqual((word >> 26, (word >> 21) & 31, (word >> 16) & 31),
                         (15, register, 0))
        return (signed16(word) << 16) & 0xFFFFFFFF

    def displacement(self, address, expected, base, opcode, base_register):
        word = self.word(address, expected)
        self.assertEqual((word >> 26, (word >> 16) & 31), (opcode, base_register))
        return (base + signed16(word)) & 0xFFFFFFFF

    def test_scaling_handle_and_override_hash_addresses(self):
        base = self.lis(0x45C1A8, 0x3C8001AD, 4)
        self.assertEqual(self.displacement(0x45C1B0, 0x9064DB38, base, 36, 4), 0x01ACDB38)
        base = self.lis(0x45D898, 0x3CA001AD, 5)
        self.assertEqual(self.displacement(0x45D8AC, 0x9065DB1C, base, 36, 5), 0x01ACDB1C)

    def test_receiver_singleton_and_concrete_vtable_store(self):
        base = self.lis(0x15616C, 0x3C600189, 3)
        self.assertEqual(self.displacement(0x156170, 0x80637C80, base, 32, 3), 0x01897C80)
        base = self.lis(0x3ADE0C, 0x3C8001AD, 4)
        instance = self.displacement(0x3ADE20, 0x30A4C25C, base, 12, 4)
        self.assertEqual(self.displacement(0x3ADE3C, 0x90E5000C, instance, 36, 5), 0x01ACC268)

    def test_variable_list_pointer_uses_signed_low_displacement(self):
        base = self.lis(0x57C174, 0x3C6001AD, 3)
        instance = self.displacement(0x57C178, 0x3063C25C, base, 12, 3)
        self.assertEqual(self.displacement(0x57C17C, 0x80630004, instance, 32, 3), 0x01ACC260)

    def test_vtable_interface_offset_and_concrete_getter_opd(self):
        base = self.lis(0x3ADE28, 0x3D40013F, 10)
        vtable = self.displacement(0x3ADE2C, 0x30EACA48, base, 12, 10)
        self.assertEqual(vtable, 0x013ECA48)
        offset = self.word(0x213E74, 0x8084001C) & 0xFFFF
        self.assertEqual(offset, 0x1C)
        opd = self.word(vtable + offset, 0x0185D558)
        self.assertEqual(self.word(opd, 0x0057C174), 0x0057C174)

    def test_float_selector_and_resource_registry_positive_displacements(self):
        base = self.lis(0x45C5E4, 0x3C80018F, 4)
        self.assertEqual(self.displacement(0x45C5E8, 0x80840B94, base, 32, 4), 0x018F0B94)
        base = self.lis(0x45CBD0, 0x3C800189, 4)
        self.assertEqual(self.displacement(0x45CBDC, 0x80846D50, base, 32, 4), 0x01896D50)


if __name__ == "__main__":
    unittest.main()
