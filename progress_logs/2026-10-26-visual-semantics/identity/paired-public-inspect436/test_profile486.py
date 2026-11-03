"""Bounded cache/lifetime controls with the actual retained instruction guards."""

import copy
import json
from pathlib import Path
import struct
import sys
import unittest

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE), str(HERE.parent / "remote-light006")]
import read_profile486 as reader

PROFILE = json.loads((HERE.parent / "peer-profile-type1-native-source433.json").read_text())
MANAGER = json.loads((HERE.parents[1] / "presentation/P27-kind6-provider031.json").read_text())
TARGET = 0x2000000021F35EC8


class Memory:
    def __init__(self, mode):
        self.mode, self.cells, self.changed, self.calls = mode, {}, False, 0
        self.manager = 0x10000000
        self.descriptor = self.manager + 0x49398 + 0x70
        self.row = self.manager + 0x40A0 + 0x20000
        self.put(0x01AD5FA4, struct.pack(">I", self.manager))
        self.put(self.descriptor, struct.pack(">4I", 0x20000, 1, 0x1438, 0x808017A5))
        body = bytearray(0x1438)
        struct.pack_into(">Q", body, 0, TARGET)
        struct.pack_into(">ifff", body, 0xB60, 40, 40.0, 40.0, 300)
        self.put(self.row, body)
        spans = PROFILE["spans"] + MANAGER["spans"]
        for span in spans:
            self.put(int(span["start"], 16), bytes.fromhex(span["raw_hex"]))
        if mode == "stride":
            self.put(self.descriptor + 8, struct.pack(">I", 0x30))
        if mode == "schema":
            self.put(self.descriptor + 12, struct.pack(">I", 0x80801810))
        if mode == "negative-count":
            self.put(self.descriptor + 4, struct.pack(">I", 0xFFFF))
        if mode == "missing":
            self.put(self.row, bytes(8))
        if mode == "duplicate":
            self.put(self.descriptor + 4, struct.pack(">I", 2))
            self.put(self.row + 0x1438, struct.pack(">Q", TARGET))

    def put(self, address, raw):
        for index, value in enumerate(raw):
            self.cells[address + index] = value

    def read_many(self, requests):
        self.calls += 1
        values = []
        for kind, address in requests:
            size = {"read32": 4, "read64": 8}[kind]
            values.append(int.from_bytes(bytes(self.cells.get(address + i, 0) for i in range(size)), "big"))
        if len(requests) == 0x1438 // 4 and not self.changed:
            self.changed = True
            if self.mode == "late-key":
                self.put(self.row, struct.pack(">Q", TARGET + 1))
            elif self.mode == "late-body":
                self.put(self.row + 0xB6C, struct.pack(">f", 301.0))
            elif self.mode == "late-descriptor":
                self.put(self.descriptor + 8, struct.pack(">I", 0x30))
            elif self.mode == "late-code":
                self.put(int(PROFILE["spans"][1]["start"], 16), bytes(4))
        return values


class Controls(unittest.TestCase):
    def test_complete_received_profile(self):
        memory = Memory("normal")
        result = reader.observe(memory, PROFILE, MANAGER, lambda: None, TARGET)
        self.assertEqual(result["status"], "observed")
        self.assertEqual((result["native"]["integer_level"], result["native"]["light"]), (40, 300))
        self.assertEqual(len(bytes.fromhex(result["native"]["row_hex"])), 0x1438)
        self.assertLessEqual(result["guest_read_bytes"], 32768)

    def test_descriptor_identity_and_late_lifetime_changes_refuse(self):
        for mode in ("stride", "schema", "negative-count", "missing", "duplicate",
                     "late-key", "late-body", "late-descriptor", "late-code"):
            with self.subTest(mode=mode), self.assertRaises(RuntimeError):
                reader.observe(Memory(mode), PROFILE, MANAGER, lambda: None, TARGET)

    def test_final_owner_guard(self):
        calls = []

        def ownership():
            calls.append(True)
            if len(calls) == 2:
                raise RuntimeError("injected late process replacement")

        with self.assertRaisesRegex(RuntimeError, "late process"):
            reader.observe(Memory("normal"), PROFILE, MANAGER, ownership, TARGET)
        self.assertEqual(len(calls), 2)

    def test_initial_owner_refusal_reads_nothing(self):
        memory = Memory("normal")

        def ownership():
            raise RuntimeError("wrong initial process")

        with self.assertRaisesRegex(RuntimeError, "initial process"):
            reader.observe(memory, PROFILE, MANAGER, ownership, TARGET)
        self.assertEqual(memory.calls, 0)


if __name__ == "__main__":
    unittest.main()
