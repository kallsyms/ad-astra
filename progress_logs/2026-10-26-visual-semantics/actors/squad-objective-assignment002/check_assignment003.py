#!/usr/bin/env python3
"""Independent synthetic boundary controls for the read-only assignment reader.

The fixture supplies source-derived layouts, not retained live actor bytes.
Whole-sample checks use the normal squad member reader, including its generation
and entity owner fences. No emulator, calls, writes or controller are used.
"""
import copy
import importlib.util
from pathlib import Path
import struct
import sys
import unittest

TOOLS = Path(__file__).resolve().parents[4] / "tools"
sys.path.insert(0, str(TOOLS))
from rpcs3_squad_targets import read_squad


def load_reader():
    path = Path(__file__).with_name("read_assignment003.py")
    spec = importlib.util.spec_from_file_location("assignment_reader", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


READER = load_reader()
ABSENT = 0xFFFFFFFF
KEY = 0x4C63792C


class Memory:
    def __init__(self):
        self.data = {}
        self.read_hook = None

    def put(self, address, data):
        self.data.update({address + index: value for index, value in enumerate(data)})

    def words(self, address, values):
        self.put(address, b"".join(value.to_bytes(4, "big") for value in values))

    def read(self, operation, address):
        if self.read_hook:
            self.read_hook(operation, address)
        size = {"read8": 1, "read16": 2, "read32": 4}[operation]
        return int.from_bytes(bytes(self.data[address + i] for i in range(size)), "big")

    def read_many(self, requests):
        return [self.read(*request) for request in requests]

    def query_string(self, name):
        if name != "uuid":
            raise AssertionError(name)
        return READER.UUID

    def status(self):
        return {"status": "running"}


class Living:
    PLAYER_KEYS = ("owner", "character_key", "body")

    @staticmethod
    def living(client, guardian, **unused):
        if guardian != 701:
            raise RuntimeError("living owner changed")
        return {"owner": 701, "character_key": "2000000021f35ec8", "body": 0x1234}


class Fixture:
    def __init__(self, attachment=4):
        self.client = Memory()
        self.resource, self.sensor = 0x60010000, 0x60020000
        self.parent, self.parent_sensor = 0x60030000, 0x60040000
        self.registry, self.authority = 0x60090000, 0x600A0000
        self.actor_data, self.entity_data = 0x60100000, 0x60300000
        self.bases = {0x1001: self.resource, 0x1002: self.parent,
                      0x2001: self.sensor, 0x2002: self.parent_sensor}
        for index in range(4):
            self.bases[0x3001 + index] = 0x600B0000 + 0x1000 * index
        self.entry = dict(key="4c63792c", variant=1, index=24,
                          sense_schema="80800357", auth_schema="8080071e",
                          resource_handle=0x1001, resource_address=self.resource,
                          sensor_address=self.sensor, activity=152)
        self.parent_entry = dict(key="4c63792c", variant=3, index=22,
                                 sense_schema="80800830", auth_schema="808004fa",
                                 resource_handle=0x1002, resource_address=self.parent,
                                 sensor_address=self.parent_sensor, activity=152)
        self.binding = dict(pid=123, process=[123, 456], guardian=701,
                            entry=self.entry, parent_entry=self.parent_entry,
                            activity_registry=1)
        memory = self.client
        memory.words(0x01ABC8AC, [0x60001000])
        memory.words(0x60001090, [152])
        memory.words(self.resource, [0x80CB9299, 0x3E4, 0x808005A7])
        memory.words(self.resource + 0x10, [1])
        memory.words(0x01A1D588, [0x60050000, 0x20])
        memory.words(0x60050034, [0x1001])
        memory.words(self.parent, [0x80CB9299, 2420, 0x80800688])
        for resource, sensor, sensor_handle, family, sense, authority in (
                (self.resource, self.sensor, 0x2001, 1, 0x80800357, 0x8080071E),
                (self.parent, self.parent_sensor, 0x2002, 3, 0x80800830, 0x808004FA)):
            index = 24 if family == 1 else 22
            memory.words(resource + 0x104, [sensor_handle])
            memory.words(sensor, [KEY, family << 24 | index, sense, authority])
            memory.put(sensor + 0x15, b"\0")
            memory.words(sensor + 0x3C, [152])
        memory.words(0x01917100, [0x50000000, 0, 0x100])
        memory.words(0x51917230, [self.registry])
        memory.put(0x01A1DEC0, b"\0\1")
        memory.words(self.sensor + 0x28, [0x10000])
        memory.put(self.sensor + 0x2C, b"\0\1")
        blob = bytearray(0x7C)
        struct.pack_into(">IbBh", blob, 0, KEY, 3, 0, 22)
        for offset in (8, 0x50, 0x58):
            struct.pack_into(">IbBh", blob, offset, 0x811C9DC5, -1, 0, -1)
        struct.pack_into(">Ihh", blob, 0x2C, 2, 5, 0)
        struct.pack_into(">II", blob, 0x44, 1, 933577933)
        struct.pack_into(">Iii", blob, 0x64, 0, 6, attachment)
        memory.put(self.authority, blob)
        memory.words(self.resource + 0x340, [KEY, 0x03000016, 6, attachment])
        memory.words(self.parent + 0x120, [0x400])
        for row in (3, 4):
            pair = [0x1001, 0] if attachment == row else [ABSENT, 0]
            memory.words(self.parent + 0x530 + 8 * row, pair)
        memory.words(self.resource + 0x394, [ABSENT, 0])
        memory.words(self.registry + 4, [1])
        memory.words(self.registry + 8, [300, 0, KEY])
        for index in range(132, 136):
            memory.words(self.registry + 0x510 + 28 * index + 12,
                         [0x3001 + index - 132, 0, ABSENT])
        memory.words(self.resource + 0x1D4, [0x3001 if attachment == 3 else 0x3003])
        memory.words(self.resource + 0x350, [0])
        memory.words(self.resource + 0x1D8, [5])
        memory.words(0x01A1E168, [self.actor_data, 0x28E0])
        memory.words(0x01A1D9E8, [self.entity_data, 0xC0])
        self.actors = []
        for index in range(5):
            actor_handle, owner = 100 + index, 500 + index
            actor = self.actor_data + actor_handle * 0x28E0
            entity = self.entity_data + owner * 0xC0
            self.actors.append(actor)
            memory.words(self.resource + 0x1DC + index * 8, [index, actor_handle])
            memory.words(actor + 0x24, [0x1001, 0, actor_handle, owner])
            memory.words(actor + 0x22C0, [ABSENT, 0x11223344, 0x55667788])
            memory.words(actor + 0x22CC, [0, 0, 0, 0, 0])
            memory.put(actor + 0x22E0, b"\0\0\0")
            memory.put(actor + 0x22E8, b"\0\4")
            row = [0] * 48
            row[3] = owner
            row[36:39] = struct.unpack(">3I", struct.pack(">3f", 40 + index, -125, 5))
            memory.words(entity, row)
        memory.words(0x01AB6710, [0x60080000])
        memory.words(0x6008000C, [12345])
        memory.words(0x0189B33C, [20 << 16])

    def sample(self):
        return READER.sample(
            self.client, copy.deepcopy(self.binding), catalog=None,
            resolve=lambda client, handle: self.bases[handle], read_squad=read_squad,
            process_identity=lambda: (123, 456), verify_peer=lambda port, pid: None,
            player_snapshot=None, cache_snapshot=None, living_reader=Living)


class AssignmentControls(unittest.TestCase):
    def test_instruction_derived_signed_bank_retains_runtime_arena_guard(self):
        for handle, bank in ((0x00CC2001, 0x261), (0x80CC2001, 0x661)):
            with self.subTest(handle=f"{handle:08x}"):
                memory = Memory()
                memory.words(0x01896D50, [0x60000000])
                memory.words(0x60000000, [0x60001000])
                table = 0x60001000 + bank * 64
                memory.words(table + 0x10, [0x60050000])
                memory.words(table + 0x30, [0x40, 0])
                memory.words(0x60050048, [0])
                self.assertEqual(READER.resolve_handle(memory, handle), 0x60050040)
                memory.words(table + 0x10, [0x71000000])
                with self.assertRaisesRegex(RuntimeError, "outside component arena"):
                    READER.resolve_handle(memory, handle)

    def test_normal_row4_uses_mode1_area_bindings_and_source_mask4(self):
        fixture = Fixture()
        result = fixture.sample()
        self.assertEqual(result["selected_area_set_index"], 134)
        self.assertTrue(result["row_chains"]["4"]["linked"])
        self.assertFalse(result["row_chains"]["3"]["linked"])
        self.assertEqual(len(result["member_goals"]), 5)
        self.assertTrue(all(item["notification_mask4"] for item in result["member_goals"]))
        self.assertEqual(result["member_goals"][0]["accepted_target_pair"],
                         [0x11223344, 0x55667788])

    def test_row3_assignment_keeps_independent_selector6(self):
        result = Fixture(attachment=3).sample()
        self.assertEqual(result["cached_selector"], 6)
        self.assertEqual(result["selected_area_set_index"], 132)
        self.assertTrue(result["row_chains"]["3"]["linked"])
        self.assertFalse(result["row_chains"]["4"]["linked"])

    def test_absent_assignment_is_recorded_without_positive_applicability(self):
        fixture = Fixture()
        fixture.client.words(fixture.resource + 0x1D4, [ABSENT])
        fixture.client.words(fixture.resource + 0x350, [ABSENT])
        result = fixture.sample()
        self.assertIsNone(result["selected_area_set_index"])
        self.assertFalse(result["assignment_matches_cached_row"])

    def test_mode0_decoy_cannot_satisfy_missing_mode1_binding(self):
        fixture = Fixture()
        address = fixture.registry + 0x510 + 28 * 134
        fixture.client.words(address, [0x3003, 0, ABSENT])
        fixture.client.words(address + 12, [ABSENT, 0, ABSENT])
        with self.assertRaisesRegex(READER.ObservationRefused, "mode1 binding unavailable"):
            fixture.sample()

    def test_foreign_area_handle_is_not_an_accepted_assignment(self):
        fixture = Fixture()
        fixture.client.words(fixture.resource + 0x1D4, [0x7777])
        with self.assertRaisesRegex(READER.ObservationRefused, "selected set does not match"):
            fixture.sample()

    def test_wrong_parent_definition_refuses_before_goal_observation(self):
        fixture = Fixture()
        fixture.client.words(fixture.parent, [0x80CB9298])
        with self.assertRaisesRegex(READER.ObservationRefused, "objective definition changed"):
            fixture.sample()

    def test_member_generation_failure_propagates(self):
        fixture = Fixture()
        fixture.client.words(fixture.actors[0] + 0x2C, [999])
        with self.assertRaisesRegex(READER.ObservationRefused, "stale actor handle"):
            fixture.sample()

    def test_accepted_target_change_invalidates_entire_sample(self):
        fixture = Fixture()
        address = fixture.actors[0] + 0x22C4
        reads = 0

        def change_on_second_read(operation, current):
            nonlocal reads
            if operation == "read32" and current == address:
                reads += 1
                if reads == 2:
                    fixture.client.words(address, [0xDEADBEEF])

        fixture.client.read_hook = change_on_second_read
        with self.assertRaisesRegex(READER.ObservationRefused, "member goal changed"):
            fixture.sample()

    def test_late_area_generation_replacement_invalidates_sample(self):
        fixture = Fixture()
        address = fixture.registry + 0x510 + 28 * 134 + 12
        reads = 0

        def replace_on_second_read(operation, current):
            nonlocal reads
            if operation == "read32" and current == address:
                reads += 1
                if reads == 2:
                    fixture.client.words(address, [0x5003])

        fixture.client.read_hook = replace_on_second_read
        with self.assertRaisesRegex(READER.ObservationRefused, "non-atomic guarded read changed"):
            fixture.sample()

    def test_owner_replacement_during_final_goal_read_propagates(self):
        fixture = Fixture()
        address = fixture.actors[0] + 0x22C4
        reads = 0

        def change_owner_on_final_goal(operation, current):
            nonlocal reads
            if operation == "read32" and current == address:
                reads += 1
                if reads == 2:
                    fixture.client.words(fixture.actors[0] + 0x30, [ABSENT])

        fixture.client.read_hook = change_owner_on_final_goal
        with self.assertRaisesRegex(READER.ObservationRefused, "late cohort lifetime changed"):
            fixture.sample()

    def test_generation_change_inside_authority_is_never_discardable_assignment(self):
        fixture = Fixture()
        address = fixture.authority + 0x44
        reads = 0

        def change_on_final_guard(operation, current):
            nonlocal reads
            if operation == "read32" and current == address:
                reads += 1
                if reads == 2:
                    fixture.client.words(address, [2])

        fixture.client.read_hook = change_on_final_guard
        with self.assertRaisesRegex(READER.ObservationRefused, "non-atomic guarded read changed"):
            fixture.sample()

    def test_attachment_change_has_exact_transient_after_full_owner_checks(self):
        fixture = Fixture()
        address = fixture.authority + 0x6C
        reads = 0

        def change_on_final_guard(operation, current):
            nonlocal reads
            if operation == "read32" and current == address:
                reads += 1
                if reads == 2:
                    fixture.client.words(address, [3])

        fixture.client.read_hook = change_on_final_guard
        with self.assertRaisesRegex(READER.ObservationRefused, "^assignment changed during observation$"):
            fixture.sample()

    def test_owner_failure_wins_over_simultaneous_goal_coherence_drift(self):
        fixture = Fixture()
        address = fixture.actors[0] + 0x22C4
        reads = 0

        def change_on_final_goal(operation, current):
            nonlocal reads
            if operation == "read32" and current == address:
                reads += 1
                if reads == 2:
                    fixture.client.words(address, [0xDEADBEEF])
                    fixture.client.words(fixture.actors[0] + 0x2C, [999])

        fixture.client.read_hook = change_on_final_goal
        with self.assertRaisesRegex(READER.ObservationRefused, "stale actor handle"):
            fixture.sample()


if __name__ == "__main__":
    unittest.main(verbosity=2)
