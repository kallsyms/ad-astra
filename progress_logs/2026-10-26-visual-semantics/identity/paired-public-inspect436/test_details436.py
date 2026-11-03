"""Dynamic type6 descriptors and exact link/member lifetime controls."""

from pathlib import Path
import struct
import sys
import unittest

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE), str(HERE.parent / "remote-light006")]
import read_details436 as reader
from test_profile436 import MANAGER, Memory as ProfileMemory, TARGET

ACCOUNT = 0x400000001ABAD13F


class Memory(ProfileMemory):
    def __init__(self, mode):
        super().__init__("normal")
        self.mode, self.changed = mode, False
        self.link_descriptor = self.manager + 0x49398 + 6 * 0x60
        self.details_descriptor = self.link_descriptor + 0x10
        self.links = self.manager + 0x40A0 + 0x8000
        self.details = self.manager + 0x40A0 + 0x9000
        self.put(self.link_descriptor, struct.pack(">4I", 0x8000, 2, 16, 0x808018DC))
        self.put(self.details_descriptor, struct.pack(">4I", 0x9000, 2, 1000, 0x8080188A))
        self.put(self.links, struct.pack(">QQ", ACCOUNT + 1, TARGET + 1))
        self.put(self.links + 16, struct.pack(">QQ", ACCOUNT, TARGET))
        self.put(self.details, struct.pack(">Q", TARGET + 1))
        row = bytearray(1000)
        struct.pack_into(">QQ", row, 0, TARGET, ACCOUNT)
        row[18:52] = "fixture".ljust(17, "\0").encode("utf-16-be")
        self.put(self.details + 1000, row)
        if mode == "wrong-link":
            self.put(self.links + 24, struct.pack(">Q", TARGET + 1))
        if mode == "wrong-member":
            self.put(self.details + 1008, struct.pack(">Q", ACCOUNT + 1))
        if mode == "duplicate-link":
            self.put(self.links, struct.pack(">Q", ACCOUNT))
        if mode == "duplicate-details":
            self.put(self.details, struct.pack(">Q", TARGET))
        if mode == "stride":
            self.put(self.details_descriptor + 8, struct.pack(">I", 16))

    def read_many(self, requests):
        values = super().read_many(requests)
        if len(requests) == 250 and not self.changed:
            self.changed = True
            if self.mode == "late-key":
                self.put(self.details + 1000, struct.pack(">Q", TARGET + 2))
            elif self.mode == "late-name":
                self.put(self.details + 1018, b"\0X")
            elif self.mode == "late-link":
                self.put(self.links + 24, struct.pack(">Q", TARGET + 2))
            elif self.mode == "late-descriptor":
                self.put(self.details_descriptor + 4, struct.pack(">I", 1))
        return values


class Controls(unittest.TestCase):
    def test_two_rows_dynamic_offsets_and_exact_account_member(self):
        value = reader.observe(Memory("normal"), MANAGER, lambda: None, ACCOUNT, TARGET)
        self.assertEqual(value["status"], "observed")
        self.assertEqual(value["native"]["members"], [dict(index=0, account_key=f"{ACCOUNT:016x}", name="fixture")])
        self.assertEqual(value["native"]["link"]["descriptor_words"][1], 2)
        self.assertEqual(value["native"]["details"]["descriptor_words"][1], 2)

    def test_wrong_or_changed_rows_refuse(self):
        for mode in ("wrong-link", "wrong-member", "duplicate-link", "duplicate-details", "stride",
                     "late-key", "late-name", "late-link", "late-descriptor"):
            with self.subTest(mode=mode), self.assertRaises(RuntimeError):
                reader.observe(Memory(mode), MANAGER, lambda: None, ACCOUNT, TARGET)

    def test_final_owner_guard(self):
        calls = []

        def ownership():
            calls.append(True)
            if len(calls) == 2:
                raise RuntimeError("late owner")

        with self.assertRaisesRegex(RuntimeError, "late owner"):
            reader.observe(Memory("normal"), MANAGER, ownership, ACCOUNT, TARGET)


if __name__ == "__main__":
    unittest.main()
