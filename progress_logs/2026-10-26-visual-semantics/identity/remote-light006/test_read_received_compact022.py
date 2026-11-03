"""Independent byte fixtures for the source-pinned received compact cache read."""

import json
from pathlib import Path
import struct
import unittest

import read_received_compact022 as probe
import read_received_compact017 as historical

HERE = Path(__file__).resolve().parent
SOURCE = probe.load_source(HERE / "received-cache-probe-source-fixture018.json")


class Memory:
    def __init__(self):
        self.data = {}
        self.requests = []
        self.before_read = None

    def put(self, location, raw):
        self.data.update({location + i: byte for i, byte in enumerate(raw)})

    def word(self, location, value):
        self.put(location, struct.pack(">I", value & 0xFFFFFFFF))

    def read_many(self, requests):
        self.requests.append(list(requests))
        if self.before_read:
            self.before_read(requests)
        result = []
        for kind, location in requests:
            size = {"read32": 4, "read64": 8}[kind]
            result.append(int.from_bytes(bytes(self.data.get(location + i, 0) for i in range(size)), "big"))
        return result


def fixture(light=8, count=2, target_index=1, relative=0x1000):
    memory = Memory()
    for window in SOURCE["code_windows"]:
        memory.put(int(window["start"], 16), bytes.fromhex(window["hex"]))
    for row in SOURCE["schema_words"]:
        memory.word(int(row["address"], 16), row["value"])
    manager = 0x31000000
    memory.word(0x01AD5FA4, manager)
    descriptor = manager + 0x49468
    # Native low signed16 count is2 even with a nonzero upper half.
    memory.put(descriptor, struct.pack(">IIII", relative, 0x7ABC0000 | count, 48, 0x80801810))
    rows = (manager + 0x40A0 + relative) & 0xFFFFFFFF
    native = bytearray(48)
    # The original runtime002 native decode independently supplies key, activity1,
    # class0, level2, light8/42, fraction0x3f103bf1 and score120 at these offsets.
    struct.pack_into(">QhbxiiIi", native, 0, probe.TARGET, 1, 0, 2, light, 0x3F103BF1, 120)
    memory.put(rows + target_index * 48, native)
    own = bytearray(native)
    struct.pack_into(">Q", own, 0, probe.OBSERVER)
    memory.put(rows, own)
    # Same-key decoys in other descriptor families must never be selected.
    other = bytearray(native)
    struct.pack_into(">i", other, 16, 999)
    memory.put(manager + 0x49398 + 1 * 0x60 + 1 * 0x10,
               struct.pack(">IIII", 0x5000, 1, 48, 0x80801810))
    memory.put(manager + 0x90A0, other)
    return memory, dict(manager=manager, descriptor=descriptor, rows=rows,
                        target=rows + target_index * 48, native=bytes(native))


class ReceivedCompactTests(unittest.TestCase):
    def observe(self, memory):
        return probe.observe(memory, SOURCE, lambda: None)

    def test_original_schema_and_wire_join(self):
        declarations = {int(row["address"], 16): row["value"] for row in SOURCE["schema_words"]}
        self.assertEqual(declarations[0x01187EEC + 0x14 + 3 * 0x28], 12)
        self.assertEqual(declarations[0x01161B94 + 0x14 + 1 * 0x28], 4)
        original = json.loads((HERE / "runtime002-native-live.json").read_text())
        for record in original["records"]:
            body, = [c for c in record["children"]
                     if c["token"] == "e274e8af" and c["fields"][3]["present"]]
            native_light = body["fields"][3]["value"][1]["value"] ^ 0x80000000
            memory, expected = fixture(native_light)
            result = self.observe(memory)
            self.assertEqual(result["native"]["row_hex"], expected["native"].hex())
            self.assertEqual(result["native"]["light_raw"], record["light"])
            self.assertEqual(result["native"]["target_key"], "200000000ef35ec8")
            self.assertEqual(result["native"]["level_raw"], 2)
            self.assertEqual(result["native"]["activity_raw"], 1)

    def test_native_negative_relative_offset_and_maximum_bound(self):
        memory, expected = fixture(42, count=64, target_index=63, relative=0xFFFFC000)
        result = self.observe(memory)
        self.assertEqual(result["native"]["rows"], expected["manager"] + 0xA0)
        self.assertEqual(result["native"]["target_index"], 63)
        self.assertEqual(result["native"]["light_raw"], 42)
        self.assertLessEqual(result["guest_read_bytes"], 3072)
        self.assertTrue(all(kind in ("read32", "read64") for requests in memory.requests for kind, _ in requests))

    def test_observer_self_rows_are_optional_information(self):
        for observer_indices in ([], [0, 1]):
            with self.subTest(observer_indices=observer_indices):
                memory, positions = fixture(42, count=3, target_index=2)
                memory.put(positions["rows"], bytes(8))
                for index in observer_indices:
                    memory.put(positions["rows"] + index * 48,
                               struct.pack(">Q", probe.OBSERVER))
                result = self.observe(memory)
                self.assertEqual(result["native"]["observer_indices"], observer_indices)
                self.assertEqual(result["native"]["target_index"], 2)
                self.assertEqual(result["native"]["row_hex"], positions["native"].hex())

    def test_invalid_source_layout_and_keys_refuse(self):
        mutations = {
            "uninitialized offset": lambda m, p: m.word(p["descriptor"], 0xFFFFFFFF),
            "zero count": lambda m, p: m.word(p["descriptor"] + 4, 0x7ABC0000),
            "negative count": lambda m, p: m.word(p["descriptor"] + 4, 0xFFFF),
            "over count": lambda m, p: m.word(p["descriptor"] + 4, 65),
            "wrong stride": lambda m, p: m.word(p["descriptor"] + 8, 32),
            "wrong manager": lambda m, p: m.word(0x01AD5FA4, 0),
            "unaligned row": lambda m, p: m.word(p["descriptor"], 0x1004),
            "missing target": lambda m, p: m.put(p["target"], bytes(8)),
            "duplicate target": lambda m, p: m.put(p["rows"], struct.pack(">Q", probe.TARGET)),
            "changed code": lambda m, p: m.word(0x0047E3CC, 0),
            "changed schema": lambda m, p: m.word(0x01161B94 + 0x14 + 0x28, 8),
        }
        for name, mutate in mutations.items():
            with self.subTest(name=name):
                memory, positions = fixture()
                mutate(memory, positions)
                with self.assertRaises(RuntimeError):
                    self.observe(memory)

    def test_descriptor_refusal_records_existing_reads_without_extra_access(self):
        memory, positions = fixture()
        memory.word(positions["descriptor"] + 8, 32)
        with self.assertRaises(probe.CacheReadRefusal) as caught:
            self.observe(memory)
        diagnostics = caught.exception.diagnostics
        self.assertEqual(diagnostics["checks_completed"], dict(
            initial_owner=True, initial_source=True, final_source=False, final_owner=False))
        self.assertEqual(diagnostics["descriptor_observations"], [dict(
            manager=positions["manager"], descriptor=positions["descriptor"],
            descriptor_words=[0x1000, 0x7ABC0002, 32, 0x80801810],
            relative_offset_raw=0x1000, count_signed16=2, stride_raw=32)])
        old_memory, old_positions = fixture()
        old_memory.word(old_positions["descriptor"] + 8, 32)
        with self.assertRaises(RuntimeError):
            historical.observe(old_memory, SOURCE, lambda: None)
        self.assertEqual(memory.requests, old_memory.requests)
        self.assertEqual(diagnostics["guest_read_bytes"], 336)
        invalid_source, _ = fixture()
        invalid_source.word(0x0047E3CC, 0)
        with self.assertRaises(RuntimeError) as unqualified:
            self.observe(invalid_source)
        self.assertNotIsInstance(unqualified.exception, probe.CacheReadRefusal)

    def test_changes_during_key_read_and_between_snapshots_refuse(self):
        for mode in ("manager", "descriptor", "key", "matched row"):
            with self.subTest(mode=mode):
                memory, positions = fixture()
                row_reads = 0

                def change(requests):
                    nonlocal row_reads
                    if requests == [("read32", positions["target"] + i) for i in range(0, 48, 4)]:
                        row_reads += 1
                        if row_reads == 1 and mode != "matched row":
                            if mode == "manager":
                                memory.word(0x01AD5FA4, positions["manager"] + 4)
                            elif mode == "descriptor":
                                memory.word(positions["descriptor"] + 12, 1)
                            else:
                                memory.put(positions["rows"], bytes(8))
                        if row_reads == 2 and mode == "matched row":
                            memory.word(positions["target"] + 16, 42)

                memory.before_read = change
                with self.assertRaises(RuntimeError):
                    self.observe(memory)

    def test_ownership_change_and_read_budget_refuse(self):
        memory, _ = fixture()
        calls = 0

        def ownership():
            nonlocal calls
            calls += 1
            if calls == 2:
                raise RuntimeError("actual process lifetime changed")

        with self.assertRaisesRegex(RuntimeError, "process lifetime"):
            probe.observe(memory, SOURCE, ownership)
        reader = probe.Reader(memory)
        with self.assertRaisesRegex(RuntimeError, "budget"):
            reader.many([("read64", 0x31000000)] * 385)
        reader = probe.Reader(memory)
        reader.deadline = 0
        with self.assertRaisesRegex(RuntimeError, "deadline"):
            reader.word(0x01AD5FA4)


if __name__ == "__main__":
    unittest.main(verbosity=2)
