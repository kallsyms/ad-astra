#!/usr/bin/env python3
"""Offline exact-layout/negative checks; no PINE or emulator connection."""

import importlib.util
from pathlib import Path
import struct
import unittest

path = Path(__file__).with_name("personal-respawn-effective-map-010.py")
spec = importlib.util.spec_from_file_location("personal_respawn_effective", path)
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


class Fake:
    def __init__(self):
        self.memory = dict(reader.CODE)
        self.memory.update({0x01897C80: 0x01ACC268, 0x01ACC25C: 0x013E9248,
                            0x01ACC268: 0x013ECA48, 0x013ECA64: 0x0185D558,
                            0x0185D558: 0x0057C174, 0x01AA947C: reader.KEY,
                            0x01ACBE74: 0x648999F4, 0x01ACBE78: 0x811C9DC5,
                            0x01ACBE7C: 0x80B1A06D, 0x01ACBE80: 0xE0,
                            0x01896D50: 0x60001000, 0x60001000: 0x60002000,
                            0x60018350: 0x60020000, 0x60018370: 12,
                            0x60018374: 0, 0x60020524: 0,
                            0x600205FC: 0x648999F4, 0x60020618: 0x40A00000,
                            0x01ACC260: 0x60004000, 0x60004000: 2})
        self.entries = [0x12345678, 0x80800004, 0, 0, 0, 0,
                        reader.KEY, reader.REAL, 0x40400000, 0, 0, 0]
        self.memory.update({0x60004004 + i * 4: value for i, value in enumerate(self.entries)})
        self.checks = 0
        self.drift = False
        self.payload_reads = 0

    def read(self, operation, address):
        assert operation == "read32"
        if self.drift and address == 0x60004024:
            self.payload_reads += 1
            if self.payload_reads > 1:
                return 0x40E00000
        return self.memory[address]

    def read_many(self, requests):
        return [self.read(operation, address) for operation, address in requests]

    def verify(self, client, binding):
        assert client is self and binding == {"qualified_owner": 7}
        self.checks += 1


class Guards(unittest.TestCase):
    def test_positive_three_five_seven(self):
        for seconds in (3, 5, 7):
            fake = Fake()
            fake.memory[0x60004024] = struct.unpack(">I", struct.pack(">f", seconds))[0]
            result = reader.snapshot(fake, {"qualified_owner": 7}, fake.verify, seconds)
            self.assertEqual(result["normal_seconds"], seconds)
            self.assertEqual(result["selected_configuration"]["default_seconds"], 5)
            self.assertEqual(fake.checks, 2)
            self.assertEqual(result["memory_writes"], 0)

    def test_exact_guards(self):
        for name, address, value in [
            ("opcode", 0x00213E74, 0), ("interface", 0x01ACC268, 0),
            ("foreign-asset", 0x01ACBE7C, 0x80B1A068),
            ("positive-datum", 0x01ACBE7C, 0x2001),
            ("offset", 0x01ACBE80, 0), ("category", 0x600205FC, 0),
            ("default", 0x60020618, 0), ("count", 0x60004000, 257),
            ("duplicate", 0x60004004, reader.KEY),
            ("schema", 0x60004020, 0x80800007),
            ("wrong-effective-value", 0x60004024, 0x40A00000),
        ]:
            with self.subTest(name=name):
                fake = Fake()
                fake.memory[address] = value
                with self.assertRaises(RuntimeError):
                    reader.snapshot(fake, {"qualified_owner": 7}, fake.verify, 3)

    def test_selected_asset_view_above_receiver_range(self):
        fake = Fake()
        base = 0x7036BA10
        slot = 0x6002051C
        fake.memory[0x60018374] = 0xFFFFFFFF
        fake.memory[slot + 8] = (slot - base) & 0xFFFFFFFF
        fake.memory[base + 0xE0] = 0x648999F4
        fake.memory[base + 0xFC] = 0x40A00000
        result = reader.snapshot(fake, {"qualified_owner": 7}, fake.verify, 3)
        self.assertEqual(result["selected_configuration"]["resolved_asset_base"], base)
        fake.memory[slot + 8] = (slot - 0x80001000) & 0xFFFFFFFF
        with self.assertRaisesRegex(RuntimeError, "asset view exceeds"):
            reader.snapshot(fake, {"qualified_owner": 7}, fake.verify, 3)

    def test_in_place_rebuild_and_owner(self):
        fake = Fake()
        fake.drift = True
        with self.assertRaisesRegex(RuntimeError, "entries changed"):
            reader.snapshot(fake, {"qualified_owner": 7}, fake.verify, 3)
        fake = Fake()
        with self.assertRaises(AssertionError):
            reader.snapshot(fake, {"qualified_owner": 8}, fake.verify, 3)


if __name__ == "__main__":
    unittest.main()
