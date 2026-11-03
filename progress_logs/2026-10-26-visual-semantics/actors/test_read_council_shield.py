"""Offline source-qualified probe guard tests; no emulator, network or writes."""
import copy
import importlib.util
from pathlib import Path
import struct
import unittest


PATH = Path(__file__).with_name("read_council_shield.py")
SPEC = importlib.util.spec_from_file_location("door_probe", PATH)
probe = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(probe)


def float_word(value):
    return int.from_bytes(struct.pack(">f", value), "big")


class Memory:
    def __init__(self):
        self.values, self.reads, self.changes = {}, {}, {}
        self.uuid, self.running = probe.UUID, "running"

    def read(self, kind, address):
        self.reads[address] = self.reads.get(address, 0) + 1
        if address in self.changes:
            sequence = self.changes[address]
            return sequence[min(self.reads[address] - 1, len(sequence) - 1)]
        return self.values[address]

    def read_many(self, requests):
        return [self.read(*request) for request in requests]

    def query_string(self, name):
        return {"uuid": self.uuid, "id": "NPUB31202", "game-version": "01.24"}[name]

    def status(self):
        return {"status": self.running}


class DoorProbeGuards(unittest.TestCase):
    def fixture(self):
        memory = Memory()
        resource, sensor, device = 0x60700000, 0x60800000, 0x60900000
        entity, handle, guardian = 0x1234A123, 0x2345B456, 0x3456C789
        entry = dict(key="f8b8a075", variant=4, index=8, resource_address=resource,
                     sensor_address=sensor, activity=4, resource_handle=0x4567D123,
                     auth_schema="808007d9", sense_schema="80800387", initial_pending=False, update_pending=False)
        memory.values.update({resource: probe.OBJECT_CONFIG, resource + 4: 0x334,
                              resource + 8: 0x808007DD, resource + 0x104: 0x5678E123,
                              resource + 0x110: 1, resource + 0x114: 1,
                              resource + 0x2E0: 0xFFFFFFFF, resource + 0x2E4: entity,
                              sensor: 0xF8B8A075, sensor + 4: 0x04000008,
                              sensor + 8: 0x80800387, sensor + 12: 0x808007D9,
                              sensor + 0x3C: 4, sensor + 0x15: 0, sensor + 0x42: 0,
                              0x01A1DEC0: 147, 0x01ABC8AC: 0x60500000,
                              0x60500090: 32})
        for index, value in enumerate([1, 0x01000000, 0, 1, 0]):
            memory.values[resource + 0x1F0 + index * 4] = value
        for index, value in enumerate([probe.DEVICE_CONFIG, 0x4B4, probe.DEVICE_SCHEMA,
                                        0, 0, handle, 0xFFFFFFFF, entity]):
            memory.values[device + index * 4] = value
        for current, target, revision, immediate in probe.CHANNEL_OFFSETS:
            memory.values.update({device + current: float_word(0), device + target: float_word(1),
                                  device + revision: 1, device + immediate: 0})
        memory.values.update({device + 0x60: 0x80000001, device + 0x64: 0,
                              device + 0x298: 1, device + 0x29C: 0})
        for index in range(8):
            memory.values[device + 0x3FC + index * 4] = 0x80000001 + index
        snapshot = {"activity_registry": 147, "sensors": [entry]}
        target = {"entity_handle": f"{entity:08x}", "definition": "8108e391"}
        calls = {"discover": 0, "resolve": 0, "peer": 0}

        def discover(client, owner, definition, schema):
            calls["discover"] += 1
            self.assertEqual((owner, definition, schema),
                             (entity, probe.DEVICE_CONFIG, probe.DEVICE_SCHEMA))
            return 101, device

        def resolve(client, candidate):
            calls["resolve"] += 1
            self.assertEqual(candidate, handle)
            return device

        def peer(port, pid):
            calls["peer"] += 1
            self.assertEqual((port, pid), (28012, 101))

        readers = dict(identity=lambda: (101, 9001), verify_peer=peer,
                       catalog=lambda client: copy.deepcopy(snapshot),
                       read_target=lambda *args: copy.deepcopy(target), discover=discover,
                       resolve=resolve, player_snapshot=lambda *args: ({"uuid": probe.UUID}, guardian))
        return memory, readers, snapshot, target, calls, resource, sensor, device, guardian

    def capture(self, fixture):
        memory, readers, _, _, _, _, _, _, guardian = fixture
        return probe.capture(memory, 101, 9001, guardian, 147, **readers)

    def test_all_channels_and_exact_sentinel_gates(self):
        fixture = self.fixture()
        result = self.capture(fixture)
        self.assertTrue(result["qualified"])
        self.assertTrue(result["device_state_stable"])
        self.assertEqual(len(result["observations"][0]["channels"]), 3)
        self.assertTrue(result["observations"][0]["group_handle_present"])
        self.assertTrue(result["observations"][0]["motion_wrapper_ready"])
        self.assertEqual((result["memory_writes"], result["inputs_sent"]), (0, 0))
        self.assertEqual(fixture[4]["peer"], 2)
        fixture = self.fixture()
        memory, _, _, _, _, _, _, device, _ = fixture
        memory.values[device + 0x60] = 0xFFFFFFFF
        memory.values[device + 0x3FC + 0x14] = 0xFFFFFFFF
        state = self.capture(fixture)["observations"][0]
        self.assertFalse(state["group_handle_present"])
        self.assertFalse(state["motion_wrapper_ready"])

    def test_motion_evolution_is_not_identity_replacement(self):
        fixture = self.fixture()
        memory, _, _, _, _, _, _, device, _ = fixture
        memory.changes[device + 0x190] = [float_word(0), float_word(0.5)]
        result = self.capture(fixture)
        self.assertFalse(result["device_state_stable"])
        self.assertEqual([s["channels"][2]["current"] for s in result["observations"]], [0, 0.5])

    def test_missing_entity_never_discovers_or_follows_device(self):
        fixture = self.fixture()
        memory, _, _, _, calls, resource, _, _, _ = fixture
        memory.values[resource + 0x2E4] = 0xFFFFFFFF
        result = self.capture(fixture)
        self.assertFalse(result["bound_entity_present"])
        self.assertEqual(result["observations"], [])
        self.assertEqual(calls["discover"], 0)

    def test_foreign_or_replaced_scopes_fail_closed(self):
        cases = ["process", "player", "uuid", "paused", "activity", "catalog",
                 "current", "initial_pending", "update_pending",
                 "object_config", "authority", "entity", "device_config", "device_owner",
                 "device_handle", "resolver", "unsafe_pointer", "nan", "range"]
        for case in cases:
            with self.subTest(case=case):
                fixture = self.fixture()
                memory, readers, snapshot, target, _, resource, _, device, _ = fixture
                if case == "process":
                    readers["identity"] = lambda: (101, 9002)
                elif case == "player":
                    readers["player_snapshot"] = lambda *args: ({"uuid": probe.UUID}, 1)
                elif case == "uuid":
                    memory.uuid = "different"
                elif case == "paused":
                    memory.running = "paused"
                elif case == "activity":
                    snapshot["activity_registry"] = 148
                elif case == "current":
                    memory.values[0x60500090] = 16
                elif case in ("initial_pending", "update_pending"):
                    snapshot["sensors"][0][case] = True
                elif case == "catalog":
                    snapshot["sensors"].append(copy.deepcopy(snapshot["sensors"][0]))
                elif case == "object_config":
                    memory.values[resource] += 1
                elif case == "authority":
                    memory.changes[resource + 0x110] = [1, 2]
                elif case == "entity":
                    readers["read_target"] = lambda *args: {"entity_handle": "11111111"}
                elif case == "device_config":
                    memory.values[device] += 1
                elif case == "device_owner":
                    memory.values[device + 0x1C] += 1
                elif case == "device_handle":
                    memory.changes[device + 0x14] = [memory.values[device + 0x14], 1]
                elif case == "resolver":
                    readers["resolve"] = lambda *args: device + 16
                elif case == "unsafe_pointer":
                    readers["discover"] = lambda *args: (101, 0x1000)
                elif case == "nan":
                    memory.values[device + 0x190] = float_word(float("nan"))
                elif case == "range":
                    memory.values[device + 0x198] = float_word(1.01)
                with self.assertRaises(RuntimeError):
                    self.capture(fixture)


if __name__ == "__main__":
    unittest.main(verbosity=2)
