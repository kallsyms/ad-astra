"""Fixed native-layout fixtures; no emulator or live memory is accessed."""
import json
from pathlib import Path
import struct
import unittest

import read_compact_only032 as probe


HERE = Path(__file__).resolve().parent
SOURCE = json.loads((HERE.parent / "remote-light006" /
                     "received-cache-probe-source-fixture018.json").read_text())
probe.install()


class Memory:
    def __init__(self):
        self.data = {}
        self.requests = []
        self.before_read = None

    def put(self, address, raw):
        self.data.update({address + index: byte for index, byte in enumerate(raw)})

    def word(self, address, value):
        self.put(address, struct.pack(">I", value))

    def read_many(self, requests):
        self.requests.append(requests)
        if self.before_read:
            self.before_read(requests)
        values = []
        for kind, address in requests:
            size = {"read32": 4, "read64": 8}[kind]
            values.append(int.from_bytes(bytes(
                self.data.get(address + offset, 0) for offset in range(size)), "big"))
        return values


def fixture():
    memory = Memory()
    for window in SOURCE["code_windows"]:
        memory.put(int(window["start"], 16), bytes.fromhex(window["hex"]))
    for row in SOURCE["schema_words"]:
        memory.word(int(row["address"], 16), row["value"])
    for address, value in probe.POOL_CODE.items():
        memory.word(address, value)
    manager = 0x31000000
    memory.word(0x01AD5FA4, manager)
    # Actual030 compact refusal header, independent source fixed pool bases.
    compact_descriptor = manager + 0x49468
    world_descriptor = manager + 0x493A8
    memory.put(compact_descriptor, struct.pack(">IIII", 76904, 231, 48, 0x80801810))
    memory.put(world_descriptor, struct.pack(">IIII", 0x640, 20, 0x908, 0x808017FD))
    compact_rows = manager + 0x16D08
    world_rows = manager + 0x46E0
    row = bytearray(48)
    struct.pack_into(">QhbxiiIi", row, 0, 0x200000000EF35EC8, 1, 0, 2, 8, 0x3F103BF1, 120)
    target = compact_rows + 230 * 48
    memory.put(target, row)
    memory.put(compact_rows, struct.pack(">Q", 0x200000010EF35EC8))
    memory.put(world_rows, struct.pack(">Q", 0x200000010EF35EC8))
    return memory, dict(manager=manager, compact_descriptor=compact_descriptor,
        world_descriptor=world_descriptor, compact_rows=compact_rows,
        world_rows=world_rows, target=target, native=bytes(row))


class PoolTests(unittest.TestCase):
    def observe(self, memory, ownership=lambda: None):
        return probe.prior.observe(memory, SOURCE, ownership)

    def test_actual_capacity_empty_slots_last_target_and_budget(self):
        memory, positions = fixture()
        result = self.observe(memory)
        row = result["native"]
        self.assertEqual(row["descriptor_words"], [76904, 231, 48, 0x80801810])
        self.assertEqual(row["target_index"], 230)
        self.assertEqual(row["empty_slots"], 229)
        self.assertEqual(row["row_hex"], positions["native"].hex())
        self.assertEqual((row["level_raw"], row["light_raw"]), (2, 8))
        self.assertTrue(row["same_key_P0_absence"]["target_absent"])
        self.assertEqual(row["same_key_P0_absence"]["slot_capacity"], 20)
        self.assertLessEqual(result["guest_read_bytes"], 12 * 1024)
        print("qualified synthetic read bytes:", result["guest_read_bytes"])

    def test_empty_world_pool_and_optional_self(self):
        memory, positions = fixture()
        memory.put(positions["world_rows"], bytes(8))
        memory.put(positions["compact_rows"], bytes(8))
        row = self.observe(memory)["native"]
        self.assertEqual(row["observer_indices"], [])
        self.assertEqual(row["same_key_P0_absence"]["empty_slots"], 20)

    def test_headers_refuse_without_capacity_search(self):
        for family in ("compact", "world"):
            for offset, wrong in [(0, 0x1000), (4, 64), (4, 232),
                                  (8, 32), (12, 0x80801811)]:
                with self.subTest(family=family, offset=offset, wrong=wrong):
                    memory, positions = fixture()
                    memory.word(positions[family + "_descriptor"] + offset, wrong)
                    with self.assertRaisesRegex(RuntimeError, "exact reserved pool"):
                        self.observe(memory)

    def test_missing_duplicate_and_present_world_target_refuse(self):
        for mode in ("missing", "duplicate", "P0 present"):
            with self.subTest(mode=mode):
                memory, positions = fixture()
                if mode == "missing":
                    memory.put(positions["target"], bytes(8))
                else:
                    location = positions["compact_rows" if mode == "duplicate" else "world_rows"]
                    memory.put(location, struct.pack(">Q", 0x200000000EF35EC8))
                with self.assertRaises(RuntimeError):
                    self.observe(memory)

    def test_key_descriptor_manager_and_target_changes_refuse(self):
        for mode in ("key", "descriptor", "manager", "target row"):
            with self.subTest(mode=mode):
                memory, positions = fixture()
                row_reads = 0

                def mutate(requests):
                    nonlocal row_reads
                    if requests == [("read32", positions["target"] + offset)
                                     for offset in range(0, 48, 4)]:
                        row_reads += 1
                        if mode == "key" and row_reads == 1:
                            memory.put(positions["compact_rows"], bytes(8))
                        if mode == "descriptor" and row_reads == 1:
                            memory.word(positions["compact_descriptor"] + 12, 0)
                        if mode == "manager" and row_reads == 1:
                            memory.word(0x01AD5FA4, positions["manager"] + 4)
                        if mode == "target row" and row_reads == 2:
                            memory.word(positions["target"] + 16, 42)
                memory.before_read = mutate
                with self.assertRaises(RuntimeError):
                    self.observe(memory)

    def test_source_and_final_owner_refuse(self):
        memory, _ = fixture()
        memory.word(0x0047CA40, 0)
        with self.assertRaisesRegex(RuntimeError, "branch/schema"):
            self.observe(memory)
        memory, _ = fixture()
        calls = 0

        def ownership():
            nonlocal calls
            calls += 1
            if calls == 2:
                raise RuntimeError("owned process lifetime changed")
        with self.assertRaisesRegex(RuntimeError, "lifetime"):
            self.observe(memory, ownership)

    def test_fixed_budget_and_deadline_refuse(self):
        memory, _ = fixture()
        reader = probe.prior.Reader(memory)
        with self.assertRaisesRegex(RuntimeError, "budget"):
            reader.many([("read64", 0x31000000)] * 1537)
        reader.deadline = 0
        with self.assertRaisesRegex(RuntimeError, "deadline"):
            reader.word(0x01AD5FA4)


if __name__ == "__main__":
    unittest.main(verbosity=2)
