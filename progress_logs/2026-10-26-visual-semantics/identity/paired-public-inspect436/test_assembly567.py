"""Exercise the complete keyed payload join with actual retained code guards."""

import json
from pathlib import Path
import struct
import sys
import tempfile
import unittest
from unittest import mock

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE), str(HERE.parent / "remote-light006")]
import read_assembly567 as reader
from test_profile486 import Memory as ProfileMemory, PROFILE, MANAGER, TARGET

PARENT = 0x400000001ABAD13F
ITEM = 0x6000000100000001
ASSEMBLY = json.loads((HERE.parent / "public-profile-assembly-source491.json").read_text())
PAYLOAD = json.loads((HERE / "keyed-payload-source493.json").read_text())
REFERENCE = json.loads((HERE.parent / "public-profile-icon-consumer565.json").read_text())
SOURCES = dict(profile=PROFILE, manager=MANAGER, assembly=ASSEMBLY, payload=PAYLOAD, reference=REFERENCE)


class Memory(ProfileMemory):
    def __init__(self, mode="normal"):
        super().__init__("normal")
        self.mode, self.item_reads = mode, 0
        self.link_descriptor = self.descriptor - 0x10
        self.item_descriptor = self.descriptor + 0x20
        self.link = self.manager + 0x40A0 + 0x10000
        self.item = self.manager + 0x40A0 + 0x30000
        self.put(self.link_descriptor, struct.pack(">4I", 0x10000, 1, 0x800, 0x8080191C))
        self.put(self.item_descriptor, struct.pack(">4I", 0x30000, 1, 0xA8, 0x80801732))
        self.put(self.link, struct.pack(">2Q", PARENT, TARGET))
        self.put(self.row + 0xAB0, struct.pack(">Q", ITEM))
        self.put(self.item, struct.pack(">Q", ITEM))
        for index in range(20):
            self.put(self.row + 0x830 + index * 0x20, struct.pack(">h", -1))
        self.put(self.row + 0x830, struct.pack(">h", 0x0e0e))
        self.put(self.row + 0x838, struct.pack(">Q", ITEM))
        self.put(self.item + 0x24, struct.pack(">h", 0x0e0e))
        for span in ASSEMBLY["spans"] + PAYLOAD["spans"] + REFERENCE["spans"]:
            self.put(int(span["start"], 16), bytes.fromhex(span["raw_hex"]))
        if mode == "reference-key-mismatch":
            self.put(self.row + 0x838, struct.pack(">Q", ITEM + 1))
        elif mode == "reference-kind-mismatch":
            self.put(self.row + 0x830, struct.pack(">h", 7))
        elif mode == "empty-reference-not-sentinel":
            self.put(self.row + 0x850, struct.pack(">h", 0))
        elif mode == "missing-link":
            self.put(self.link, bytes(8))
        elif mode == "foreign-target":
            self.put(self.link + 8, struct.pack(">Q", TARGET + 1))
        elif mode == "duplicate-link":
            self.put(self.link_descriptor + 4, struct.pack(">I", 2))
            self.put(self.link + 0x800, struct.pack(">2Q", PARENT, TARGET))
        elif mode == "missing-profile":
            self.put(self.row, bytes(8))
        elif mode == "missing-item":
            self.put(self.item, bytes(8))
        elif mode == "duplicate-item":
            self.put(self.item_descriptor + 4, struct.pack(">I", 2))
            self.put(self.item + 0xA8, struct.pack(">Q", ITEM))
        elif mode == "duplicate-equipped":
            self.put(self.row + 0xAB8, struct.pack(">Q", ITEM))
        elif mode == "empty-equipped":
            self.put(self.row + 0xAB0, bytes(8))
        elif mode == "foreign-item-schema":
            self.put(self.item_descriptor + 12, struct.pack(">I", 0x808017A5))
        elif mode == "negative-item-count":
            self.put(self.item_descriptor + 4, struct.pack(">I", 0xFFFF))

    def read_many(self, requests):
        values = super().read_many(requests)
        if len(requests) == 0xA8 // 4 and requests[0] == ("read32", self.item):
            self.item_reads += 1
            if self.mode == "late-reference-key":
                self.put(self.row + 0x838, struct.pack(">Q", ITEM + 1))
            elif self.mode == "late-reference-kind":
                self.put(self.row + 0x830, struct.pack(">h", 7))
            elif self.mode == "late-reference-metadata":
                self.put(self.row + 0x840, struct.pack(">I", 7))
            elif self.mode == "late-link-target":
                self.put(self.link + 8, struct.pack(">Q", TARGET + 1))
            elif self.mode == "late-equipped":
                self.put(self.row + 0xAB0, struct.pack(">Q", ITEM + 1))
            elif self.mode == "late-item-key":
                self.put(self.item, struct.pack(">Q", ITEM + 1))
            elif self.mode == "late-item-body":
                self.put(self.item + 0x20, struct.pack(">I", 7))
            elif self.mode == "late-manager":
                self.put(0x01AD5FA4, struct.pack(">I", self.manager + 8))
            elif self.mode == "late-link-code":
                self.put(int(ASSEMBLY["spans"][0]["start"], 16), bytes(4))
        return values


class Controls(unittest.TestCase):
    def test_exact_populated_link_profile_and_equipped_row(self):
        result = reader.observe(Memory(), SOURCES, lambda: None, PARENT, TARGET)
        native = result["native"]
        self.assertEqual(result["status"], "observed")
        self.assertEqual(native["link"]["key"], f"{PARENT:016x}")
        self.assertEqual(native["profile"]["key"], f"{TARGET:016x}")
        self.assertEqual(native["items"][0]["key"], f"{ITEM:016x}")
        self.assertEqual((native["integer_level"], native["light"]), (40, 300.0))
        self.assertEqual(len(native["equipped_keys"]), 20)
        self.assertLessEqual(result["guest_read_bytes"], 32768)

    def test_missing_foreign_duplicate_and_late_changes_refuse(self):
        for mode in ("missing-link", "foreign-target", "duplicate-link",
                     "missing-profile", "missing-item", "duplicate-item",
                     "duplicate-equipped", "empty-equipped", "foreign-item-schema",
                     "negative-item-count", "late-link-target", "late-equipped",
                     "late-item-key", "late-item-body", "late-manager", "late-link-code",
                     "reference-key-mismatch", "reference-kind-mismatch",
                     "empty-reference-not-sentinel", "late-reference-key",
                     "late-reference-kind", "late-reference-metadata"):
            with self.subTest(mode=mode), self.assertRaises(RuntimeError):
                reader.observe(Memory(mode), SOURCES, lambda: None, PARENT, TARGET)

    def test_all_twenty_slots_fit_exact_bound(self):
        memory = Memory()
        keys = [ITEM + index for index in range(20)]
        memory.put(memory.row + 0xAB0, struct.pack(">20Q", *keys))
        memory.put(memory.item_descriptor + 4, struct.pack(">I", 20))
        for index, key in enumerate(keys):
            memory.put(memory.item + index * 0xA8, struct.pack(">Q", key))
            memory.put(memory.item + index * 0xA8 + 0x24, struct.pack(">h", 0x0e0e))
            memory.put(memory.row + 0x830 + index * 0x20, struct.pack(">h", 0x0e0e))
            memory.put(memory.row + 0x838 + index * 0x20, struct.pack(">Q", key))
        result = reader.observe(memory, SOURCES, lambda: None, PARENT, TARGET)
        self.assertEqual(len(result["native"]["items"]), 20)
        self.assertEqual(result["native"]["equipped_keys"][-1], f"{keys[-1]:016x}")
        self.assertLessEqual(result["guest_read_bytes"], 32768)

    def test_late_owner_replacement_refuses(self):
        calls = []

        def ownership():
            calls.append(True)
            if len(calls) == 2:
                raise RuntimeError("late process replacement")

        with self.assertRaisesRegex(RuntimeError, "late process"):
            reader.observe(Memory(), SOURCES, ownership, PARENT, TARGET)

    def test_wrong_initial_owner_reads_nothing(self):
        memory = Memory()

        def ownership():
            raise RuntimeError("wrong initial owner")

        with self.assertRaisesRegex(RuntimeError, "initial owner"):
            reader.observe(memory, SOURCES, ownership, PARENT, TARGET)
        self.assertEqual(memory.calls, 0)

    def test_real_entrypoint_refuses_unavailable_output_before_native_reads(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            existing = root / "existing.json"
            existing.write_text("preserve original\n")
            for output, error in [(existing, FileExistsError),
                                  (root / "absent/output.json", FileNotFoundError)]:
                args = ["read_assembly493.py", "--pid", "1", "--start-ticks", "1",
                        "--parent-key", f"{PARENT:016x}", "--target-key", f"{TARGET:016x}",
                        "--profile-source", str(HERE.parent / "peer-profile-type1-native-source433.json"),
                        "--manager-source", str(HERE.parents[1] / "presentation/P27-kind6-provider031.json"),
                        "--assembly-source", str(HERE.parent / "public-profile-assembly-source491.json"),
                        "--payload-source", str(HERE / "keyed-payload-source493.json"),
                        "--reference-source", str(HERE.parent / "public-profile-icon-consumer565.json"),
                        "--output", str(output)]
                with self.subTest(output=str(output)), mock.patch.object(sys, "argv", args):
                    with mock.patch.object(reader.profile.cache, "Reader") as native_reader:
                        with self.assertRaises(error):
                            reader.main()
                        native_reader.assert_not_called()
            self.assertEqual(existing.read_text(), "preserve original\n")


if __name__ == "__main__":
    unittest.main()
