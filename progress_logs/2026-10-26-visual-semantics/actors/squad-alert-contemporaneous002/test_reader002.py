"""Fixed-layout guard checks for the bounded Alert002 reader."""

import copy
from pathlib import Path
import struct
import sys
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).parent))
import read_alert002 as reader


class Fixture:
    resource, sensor, metadata = 0x60001000, 0x60002000, 0x60003000
    handle, sensor_handle = 0x12345, 0x23456
    owner = 0x10000001

    def __init__(self):
        self.data = {}
        self.words(0x01ABC8AC, [0x100000])
        self.words(0x100090, [152])
        self.set(0x01A1DEC0, 19, 2)
        self.words(self.resource, [0x80CB0000, 0x3E4, 0x808005A7])
        self.words(self.resource + 0x10, [1])
        self.words(0x01A1D588, [self.metadata, 0x20])
        self.words(self.metadata + 0x34, [self.handle])
        self.words(self.resource + 0x104, [self.sensor_handle])
        self.words(self.sensor, [int(reader.KEY, 16), 0x01000018, 0x80800357, 0x8080071E])
        self.set(self.sensor + 0x15, 0, 1)
        self.words(self.sensor + 0x3C, [19])
        self.words(0x01917100, [0, 0, 0x80])
        self.words(self.sensor + 0x28, [0x20])
        self.set(self.sensor + 0x2C, 2, 2)
        self.words(0x01917230, [0x60004000])
        authority = bytearray(0x7C)
        struct.pack_into(">IbBh", authority, 0, int(reader.KEY, 16), 3, 0, 22)
        for offset in (8, 0x50, 0x58):
            struct.pack_into(">IbBh", authority, offset, 0x811C9DC5, -1, 0, -1)
        struct.pack_into(">Ihh", authority, 0x2C, 2, 5, 0)
        struct.pack_into(">III", authority, 0x44, 1, 123, 0x811C9DC5)
        struct.pack_into(">IIIIII", authority, 0x60, 1, 0, 6, 4, 0, 0)
        authority[0x75] = 2
        struct.pack_into(">I", authority, 0x78, 0x811C9DC5)
        for i, value in enumerate(authority):
            self.set(0x60004020 + i, value, 1)
        self.set(self.resource + 0x1BC, 4, 1)
        self.set(self.resource + 0x121, 3, 1)
        self.words(0x01AB6710, [0x200000])
        self.words(0x20000C, [500])
        self.targets = []
        for i in range(5):
            address = 0x60010000 + i * 0x28E0
            self.set(address + 0x21D2, 10, 1)
            self.targets.append(dict(actor_handle=f"{0x1000 + i:08x}", owner=0x2000 + i,
                                     actor_address=address, position=[float(i), 0, 0]))
        self.binding = dict(pid=123, process=[123, 456], guardian=self.owner,
                            activity_registry=19,
                            entry=dict(key=reader.KEY, variant=1, index=24,
                                       sense_schema="80800357", auth_schema="8080071e",
                                       resource_handle=self.handle, sensor_handle=self.sensor_handle,
                                       component_offset=0, activity=19))
        self.transition = False
        self.alert_reads = {}

    def set(self, address, value, size):
        for i, byte in enumerate(value.to_bytes(size, "big")):
            self.data[address + i] = byte

    def words(self, address, values):
        for i, value in enumerate(values):
            self.set(address + 4 * i, value, 4)

    def read_many(self, operations):
        result = []
        for operation, address in operations:
            size = {"read8": 1, "read16": 2, "read32": 4}[operation]
            if self.transition and address in (self.resource + 0x1BC, self.resource + 0x121):
                count = self.alert_reads.get(address, 0)
                self.alert_reads[address] = count + 1
                result.append((4 if count == 0 else 8) if address == self.resource + 0x1BC else (3 if count == 0 else 2))
            else:
                result.append(int.from_bytes(bytes(self.data.get(address + i, 0) for i in range(size)), "big"))
        return result

    def read(self, operation, address):
        return self.read_many([(operation, address)])[0]

    def query_string(self, _):
        return reader.UUID

    def status(self):
        return {"status": "running"}

    def resolve(self, _, handle):
        return {self.handle: self.resource, self.sensor_handle: self.sensor}[handle]

    def squad(self, _, entry):
        assert entry["resource_address"] == self.resource
        return dict(member_count=5, unresolved=[], targets=copy.deepcopy(self.targets),
                    alive_status_known=False)

    def run(self, **changes):
        dependencies = dict(process_identity=lambda: (123, 456),
                            verify_peer=lambda *_: None,
                            player_snapshot=lambda *_: ({"position": [1, 2, 3]}, self.owner),
                            read_squad=self.squad)
        dependencies.update(changes)
        with patch.object(reader.retained, "resolve_handle", self.resolve):
            return reader.sample(self, self.binding, **dependencies)


class ReaderChecks(unittest.TestCase):
    def setUp(self):
        self.f = Fixture()

    def refuses(self, text):
        with self.assertRaisesRegex(RuntimeError, text):
            self.f.run()

    def test_complete_fixed_source_sample(self):
        row = self.f.run()
        self.assertTrue(row["steady"] and row["flags_enum_consistent"])
        self.assertEqual(row["alert_after"]["native_enum"], 3)
        self.assertFalse(row["member_life_proven"])
        self.assertLess(row["selected_read_bytes"], 16384)

    def test_native_flag_mapping(self):
        self.assertEqual([reader.mapped_alert(x) for x in (0, 2, 8, 4, 14)], [0, 1, 2, 3, 3])

    def test_neighbor_bytes_cannot_change_byte_flag(self):
        self.f.words(self.f.resource + 0x1BC, [0x0B884204])
        self.f.set(self.f.resource + 0x121, 2, 1)
        row = self.f.run()
        self.assertEqual(row["alert_after"]["flags"], 0x0B)
        self.assertEqual(row["alert_after"]["native_enum"], 2)
        self.assertTrue(row["flags_enum_consistent"])
        # The original aligned word preserves that same leading byte. Its
        # trailing low4 must not be treated as this flag's active bits.
        self.assertEqual(int.from_bytes(bytes.fromhex("0b884204"), "big") >> 24, 0x0B)
        self.assertEqual(reader.mapped_alert(0x0B884204), 3)

    def test_current_refusal(self):
        self.f.words(0x100090, [160])
        self.refuses("Current152")

    def test_process_start_refusal(self):
        with self.assertRaisesRegex(RuntimeError, "process lifetime"):
            self.f.run(process_identity=lambda: (123, 999))

    def test_schema_refusal(self):
        self.f.binding["entry"]["sense_schema"] = "80800387"
        self.refuses("source/schema")

    def test_full_resource_generation_refusal(self):
        self.f.words(self.f.metadata + 0x34, [self.f.handle + 1])
        self.refuses("resource generation")

    def test_sensor_generation_refusal(self):
        self.f.words(self.f.resource + 0x104, [self.f.sensor_handle + 1])
        self.refuses("sensor generation")

    def test_sensor_identity_refusal(self):
        self.f.words(self.f.sensor, [0x11111111])
        self.refuses("sensor identity")

    def test_pending_authority_refusal(self):
        self.f.set(self.f.sensor + 0x15, 1, 1)
        self.refuses("authority is pending")

    def test_changed_authority_refusal(self):
        self.f.binding["authority"] = {"Generation": 2}
        self.refuses("squad authority changed")

    def test_changed_cohort_refusal(self):
        self.f.binding["members"] = [["00000000", 1]]
        self.refuses("cohort lifetime changed")

    def test_late_owner_refusal(self):
        count = 0
        def squad(c, entry):
            nonlocal count
            value = self.f.squad(c, entry)
            count += 1
            if count == 2:
                value["targets"][0]["owner"] += 1
            return value
        with self.assertRaisesRegex(RuntimeError, "late member lifetime"):
            self.f.run(read_squad=squad)

    def test_native_enum_range_refusal(self):
        self.f.set(self.f.resource + 0x121, 4, 1)
        self.refuses("cached alert enum")

    def test_update_crossing_preserved(self):
        self.f.transition = True
        row = self.f.run()
        self.assertFalse(row["steady"] or row["flags_enum_consistent"])
        self.assertEqual((row["alert_before"]["native_enum"], row["alert_after"]["native_enum"]), (3, 2))

    def test_read_budget_refusal(self):
        bounded = reader.BoundedClient(self.f)
        with self.assertRaisesRegex(RuntimeError, "read budget"):
            bounded.read_many([("read32", 0x10000)] * 4097)


if __name__ == "__main__":
    unittest.main()
