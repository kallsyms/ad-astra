"""Independent typed-memory and trace-window success/refusal fixtures."""

from pathlib import Path
import struct
import sys
import tempfile
import unittest

import read_contact_provider027 as probe

TOOLS = Path("/run/tools") if Path("/run/tools").exists() else Path(__file__).resolve().parents[4] / "tools"
sys.path.insert(0, str(TOOLS))

WIDGET = 0x30000000
COMPACT = 0x31000000
WORLD = 0x32000000


class Memory:
    def __init__(self):
        self.words = {}
        self.requests = []
        self.change_light = False
        self.light_reads = 0

    def put(self, address, value, size=4):
        blob = value.to_bytes(size, "big")
        for offset in range(0, size, 4):
            self.words[address + offset] = int.from_bytes(blob[offset:offset + 4], "big")

    def read_many(self, requests):
        result = []
        for kind, address in requests:
            self.requests.append((kind, address))
            if address == WIDGET + 0x228:
                self.light_reads += 1
                if self.change_light and self.light_reads == 2:
                    self.words[address] = 42
            value = self.words[address]
            if kind == "read64":
                value = (value << 32) | self.words[address + 4]
            result.append(value)
        return result


def fixture():
    source = probe.load_source(Path(__file__).with_name("getter-source026.json"))
    memory = Memory()
    for window in source["code_windows"] + source["schema_windows"]:
        blob = bytes.fromhex(window["hex"])
        for offset in range(0, len(blob), 4):
            memory.put(int(window["start"], 16) + offset, int.from_bytes(blob[offset:offset + 4], "big"))
    memory.put(0x018E7458, 0xFAE11F289BC18BA9, 8)
    for offset, value in [(0, 0x013F6050), (8, 0x018E7450), (0x50, 0x01C62EA8),
                          (0x14, 0xBCEBA24A), (0xB8, 0x02000000),
                          (0x118, WIDGET + 0xA8), (0x120, 0x013F4BB8),
                          (0x228, 8), (0x230, 2)]:
        memory.put(WIDGET + offset, value)
    memory.put(WIDGET + 0xA8, probe.ACCOUNT, 8)
    memory.put(WIDGET + 0xB0, probe.CHARACTER, 8)
    memory.put(COMPACT, probe.CHARACTER, 8)
    memory.put(COMPACT + 0xC, 2)
    memory.put(COMPACT + 0x10, 8)
    memory.put(WORLD, probe.CHARACTER, 8)
    for offset, value in [(0x30, 2), (0x34, 0x40000000),
                          (0x38, 0x40000000), (0x3C, 0x41000000)]:
        memory.put(WORLD + offset, value)
    for index in range(16):
        memory.put(WORLD + 0x6F8 + index * 8, 0 if index == 0 else 0xFF000000)
        memory.put(WORLD + 0x6FC + index * 8, 8 if index == 0 else 0)
    window = {
        probe.PROVIDER_PC: {"count": 2, "hits": [{"r24": WIDGET + 0x118, "r27": WORLD, "r28": COMPACT}]},
        probe.GETTER_PC: {"count": 2, "hits": [{"r3": WIDGET + 0x120}]},
    }
    return source, memory, window


class ContactProviderTests(unittest.TestCase):
    def test_same_remote_getter_and_preferred_record(self):
        source, memory, window = fixture()
        checks = []
        result = probe.observe(memory, source, window, lambda: checks.append(True))
        self.assertEqual(result["status"], "observed")
        self.assertEqual(result["native"]["provider_branch"], "raw-type0")
        self.assertEqual(result["native"]["contact_integer"], 8)
        self.assertEqual(result["native"]["compact_light"], 8)
        self.assertEqual(result["native"]["preferred"]["stat_words"][1], 8)
        self.assertEqual(len(checks), 2)
        self.assertLess(result["requested_guest_bytes"], probe.MAX_BYTES)

    def test_missing_preferred_is_explicit_fallback(self):
        source, memory, window = fixture()
        window[probe.PROVIDER_PC]["hits"][0]["r27"] = 0
        result = probe.observe(memory, source, window, lambda: None)
        self.assertEqual(result["native"]["provider_branch"], "compact-fallback")
        self.assertFalse(any(address >= WORLD for _, address in memory.requests))

    def test_wrong_tuple_stops_before_provider_memory(self):
        source, memory, window = fixture()
        memory.put(WIDGET + 0xB0, 0x200000010EF35EC8, 8)
        with self.assertRaisesRegex(RuntimeError, "found0"):
            probe.observe(memory, source, window, lambda: None)
        self.assertFalse(any(COMPACT <= address <= WORLD + 0x908 for _, address in memory.requests))

    def test_unmatched_getter_does_not_borrow_other_receiver(self):
        source, memory, window = fixture()
        window[probe.GETTER_PC]["hits"][0]["r3"] += 8
        with self.assertRaisesRegex(RuntimeError, "found0"):
            probe.observe(memory, source, window, lambda: None)

    def test_changed_native_source_refuses_before_widget(self):
        source, memory, window = fixture()
        memory.put(int(source["code_windows"][0]["start"], 16), 0)
        with self.assertRaisesRegex(RuntimeError, "source differs"):
            probe.observe(memory, source, window, lambda: None)
        self.assertFalse(any(WIDGET <= address < WIDGET + 0x2B8 for _, address in memory.requests))

    def test_foreign_provider_key_and_stale_value_refuse(self):
        source, memory, window = fixture()
        memory.put(WORLD, 0x200000010EF35EC8, 8)
        with self.assertRaisesRegex(RuntimeError, "type0 character key differs"):
            probe.observe(memory, source, window, lambda: None)
        source, memory, window = fixture()
        memory.change_light = True
        with self.assertRaisesRegex(RuntimeError, "changed across snapshots"):
            probe.observe(memory, source, window, lambda: None)

    def test_trace_window_needs_supported_fresh_exact_pcs(self):
        def log(count, extra=""):
            counts = f"counts;000f7cf8=100;0088ada4={count};00f5a700={count}" + extra
            return (f"Qd1TraceDump:0088ada4:10 -> {counts}|hit,0088ada4,1,0,0,r24=30000118,r27=32000000,r28=31000000\n"
                    f"Qd1TraceDump:00f5a700:10 -> {counts}|hit,00f5a700,1,0,0,r3=30000120\n")
        with tempfile.TemporaryDirectory() as directory:
            before, after = [Path(directory) / name for name in ("before.log", "after.log")]
            before.write_text(log(1))
            after.write_text(log(2))
            self.assertEqual(probe.trace_window(before, after)[probe.GETTER_PC]["count"], 2)
            after.write_text(log(1))
            with self.assertRaisesRegex(ValueError, "no new"):
                probe.trace_window(before, after)
            after.write_text(log(2).replace("000f7cf8=100", "000f7cf8=0"))
            with self.assertRaisesRegex(ValueError, "positive execution"):
                probe.trace_window(before, after)
            after.write_text(log(2).replace("000f7cf8=100", "000f7cf8=99"))
            with self.assertRaisesRegex(ValueError, "control reset"):
                probe.trace_window(before, after)
            after.write_text(log(2, ";00012344=1"))
            with self.assertRaisesRegex(ValueError, "unexpected active"):
                probe.trace_window(before, after)
            after.write_text("Qd1TraceDump:0088ada4:10 -> \nQd1TraceDump:00f5a700:10 -> \n")
            with self.assertRaisesRegex(ValueError, "capability"):
                probe.trace_window(before, after)


if __name__ == "__main__":
    unittest.main()
