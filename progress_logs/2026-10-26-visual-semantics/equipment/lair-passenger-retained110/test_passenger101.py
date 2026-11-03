"""Finite native-layout controls, independent of a running emulator."""
import importlib.util
import json
from pathlib import Path
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("passenger014", HERE / "read_passenger101.py")
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)
SOURCE = json.loads((HERE / "source022.json").read_text())


class Memory:
    def __init__(self):
        self.data = {}

    def put(self, address, value, size=4):
        for index, byte in enumerate(value.to_bytes(size, "big")):
            self.data[address + index] = byte

    def words(self, address, values):
        for index, value in enumerate(values):
            self.put(address + index * 4, value)

    def read_many(self, operations):
        result = []
        for op, address in operations:
            size = {"read8": 1, "read16": 2, "read32": 4, "read64": 8}[op]
            result.append(int.from_bytes(bytes(self.data.get(address + i, 0) for i in range(size)), "big"))
        return result


class Fixture:
    """Installed three-component layouts plus native weak-facade/engine rows."""
    def __init__(self, attached=True):
        self.memory = Memory()
        m = self.memory
        self.components = {4: 0x60100000, 6: 0x60110000, 21: 0x60120000}
        self.handles = {4: 0x00000104, 6: 0x00000106, 21: 0x00000115}
        self.sensors = {4: 0x60200000, 6: 0x60210000, 21: 0x60220000}
        self.owners = {4: 0x00400010, 6: 0x00400011}
        m.put(0x01896D50, 0x00200000)
        m.put(0x00200000, 0x00210000)
        m.put(0x01896D4C, 0x00220000)
        m.put(0x00220000, 0x00300000)
        m.put(0x00220010, 0x40)
        m.words(0x01917100, [0x100, 0, 0x40])
        m.put(0x01A1DEC0, 1, 2)
        m.put(0x01917100 + 0x100 + 0x40 + 0x30, 0x00400000)
        m.put(0x00400004, 1)
        m.words(0x00400008, [32, 0, 0x634863C2])
        m.words(0x01A1D9E8, [0x61000000, 0xC0, 8192])
        m.words(0x01A1D588, [0x63000000, 0x18])
        self.owner_rows = {}
        for owner in [0x00400010, 0x00400011, 0x00400012]:
            address = 0x61000000 + (owner & 8191) * 0xC0
            self.owner_rows[owner] = address
            m.put(address + 12, owner)
            m.put(address + 0x2C, reader.ABSENT)
        for index, body in self.components.items():
            family, tag, offset, schema, sense, auth = reader.COMPONENTS[index]
            handle = self.handles[index]
            self.resource(handle, body)
            m.put(body + 0x10, 0xA000 | index)
            m.put(0x63000000 + index * 0x18 + 0x14, handle)
            m.words(body, [tag, offset, schema])
            sensor_handle = handle + 0x1000
            self.resource(sensor_handle, self.sensors[index])
            m.put(body + 0x104, sensor_handle)
            m.words(self.sensors[index], [0x634863C2, family << 24 | index, sense, auth])
            m.put(self.sensors[index] + 0x3C, 2)
            m.words(0x00400510 + index * 28, [handle, 0, 0])
        definition = 0x60300000
        self.resource(0x80CB8EDA, definition)
        m.words(definition + 0x154 + 0x44, [0x634863C2, 0x02000006])
        sensor = self.sensors[21]
        m.put(sensor + 0x28, 0x1000)
        m.put(sensor + 0x2C, 2, 2)
        m.put(0x01917100 + 0x100 + 2 * 0x40 + 0x30, 0x62000000)
        self.authority = 0x62001000
        null = [0x811C9DC5, 0xFF00FFFF]
        ref = [0x634863C2, 0x02000004] if attached else null
        m.words(self.authority, [1 if attached else 2, *ref])
        m.words(self.components[21] + 0x108, [1 if attached else 2, *ref])
        for index in (4, 6):
            self.weak(self.components[index] + 0x2E0, self.owners[index], 9)
            m.words(self.components[index] + 0xA18,
                    [0x634863C2, 0x02000006] if attached and index == 4 else null)
        m.put(self.owner_rows[self.owners[4]] + 0x2C, self.owners[6] if attached else reader.ABSENT)
        for address, value in SOURCE["code_words"].items():
            m.put(int(address, 16), value)

    def resource(self, handle, resolved):
        signed = handle if handle < 0x80000000 else handle - 0x100000000
        shifted = (signed >> 13) & 0xFFFFFFFF
        bank = shifted & ((shifted >> 18) | 0x3FF)
        table = 0x00210000 + bank * 64
        data, stride = 0x40000000, 0x1000
        self.memory.put(table + 0x10, data)
        self.memory.words(table + 0x30, [stride, 0xFFFFFFFF])
        slot = data + (handle & 8191) * stride
        self.memory.put(slot + 8, (slot - resolved) & 0xFFFFFFFF)

    def weak(self, address, handle, counter):
        m = self.memory
        m.words(address, [counter, handle])
        bank = (handle >> 13) & (0x3FFF if handle & 0x80000000 else 0x3FF)
        facade, metadata = 0x01000000 + bank * 0x100, 0x02000000 + bank * 0x100
        data = 0x50000000 + bank * 0x10000
        m.put(0x00300000 + bank * 0x40 + 0x18, facade)
        m.put(facade, metadata)
        m.put(metadata + 0x1C, 8192, 2)
        m.put(facade + 8, data)
        m.words(facade + 0x18, [0, 4])
        m.put(data + (handle & 8191) * 4, counter)

    def sample(self):
        return reader.sample(self.memory, lambda _: {"process": [11, 22], "character": "200000000ef35ec8"}, SOURCE)


class PassengerControls(unittest.TestCase):
    def test_preactivation_counter_mismatch_is_resolver_absent_only(self):
        fixture = Fixture()
        null = [0x811C9DC5, 0xFF00FFFF]
        fixture.memory.words(fixture.authority, [0, *null])
        fixture.memory.words(fixture.components[21] + 0x108, [0, *null])
        for index in (4, 6):
            fixture.memory.words(fixture.components[index] + 0x2E0, [0, 0])
            fixture.weak(fixture.components[index] + 0x2E0, 0, 7)
            fixture.memory.words(fixture.components[index] + 0x2E0, [0, 0])
        result = fixture.sample()
        self.assertTrue(result["qualified"], result)
        self.assertTrue(result["preactivation_only"])
        self.assertNotIn("engine_parent_matches_carrier", result)
        self.assertTrue(all(x["entity_absent"] and "entity" not in x for x in result["actors"].values()))
        self.assertTrue(all("resolver_absent" in x for x in result["weak_attempts"]))

    def test_active_zero_weak_pair_does_not_bypass_generation(self):
        fixture = Fixture()
        fixture.weak(fixture.components[4] + 0x2E0, 0, 7)
        fixture.memory.words(fixture.components[4] + 0x2E0, [0, 0])
        result = fixture.sample()
        self.assertFalse(result["qualified"])
        self.assertIn("counter differs", result["error"])

    def test_exact_attach_and_full_parent(self):
        result = Fixture().sample()
        self.assertTrue(result["qualified"], result)
        self.assertTrue(result["engine_parent_matches_carrier"])
        self.assertEqual(result["cached_ref"], dict(registry="634863c2", family=2, index=4))
        self.assertEqual(result["actors"]["4"]["requested_carrier"]["index"], 6)

    def test_release_preserves_distinct_observations(self):
        result = Fixture(False).sample()
        self.assertTrue(result["qualified"], result)
        self.assertFalse(result["engine_parent_matches_carrier"])
        self.assertEqual(result["cached_ref"]["family"], -1)

    def test_requested_carrier_is_not_engine_parent(self):
        fixture = Fixture()
        fixture.memory.put(fixture.owner_rows[fixture.owners[4]] + 0x2C, 0x00400012)
        result = fixture.sample()
        self.assertTrue(result["qualified"], result)
        self.assertFalse(result["engine_parent_matches_carrier"])
        self.assertEqual(result["actors"]["4"]["requested_carrier"]["index"], 6)

    def test_cache_lag_does_not_become_application(self):
        fixture = Fixture()
        fixture.memory.put(fixture.authority, 2)
        result = fixture.sample()
        self.assertTrue(result["qualified"], result)
        self.assertFalse(result["scalar_applied"])

    def test_stale_weak_counter_retains_attempt(self):
        fixture = Fixture()
        fixture.memory.put(fixture.components[4] + 0x2E0, 10)
        result = fixture.sample()
        self.assertFalse(result["qualified"])
        self.assertIn("counter differs", result["error"])
        self.assertEqual(result["weak_attempts"][-1]["counter"], 10)
        self.assertTrue(result["retained_typed_words"])

    def test_compact_component_metadata_is_not_a_weak_pair(self):
        fixture = Fixture()
        fixture.memory.put(fixture.components[4] + 0x14, 0xDEADBEEF)
        result = fixture.sample()
        self.assertTrue(result["qualified"], result)
        self.assertEqual(result["component_metadata_attempts"][0]["compact"], 0xA004)
        self.assertEqual(len(result["weak_attempts"]), 2)

    def test_stale_full_component_token_retains_metadata(self):
        fixture = Fixture()
        fixture.memory.put(0x63000000 + 4 * 0x18 + 0x14, 0x20000104)
        result = fixture.sample()
        self.assertFalse(result["qualified"])
        self.assertIn("component full resource generation", result["error"])
        self.assertEqual(result["component_metadata_attempts"][0]["full_resource_token"], 0x20000104)

    def test_stale_full_entity_owner(self):
        fixture = Fixture()
        fixture.memory.put(fixture.owner_rows[fixture.owners[4]] + 12, 0x00800010)
        self.assertFalse(fixture.sample()["qualified"])

    def test_owner_replacement_after_last_requested_reference_read(self):
        fixture = Fixture()
        original = fixture.memory.read_many
        seen = 0

        def replace_after_dynamic(operations):
            nonlocal seen
            result = original(operations)
            if operations == [("read32", fixture.components[4] + 0xA18),
                              ("read32", fixture.components[4] + 0xA1C)]:
                seen += 1
                if seen == 2:
                    fixture.memory.put(fixture.owner_rows[fixture.owners[4]] + 12, 0x00800010)
            return result

        fixture.memory.read_many = replace_after_dynamic
        result = fixture.sample()
        self.assertFalse(result["qualified"])
        self.assertIn("lifetime bracket", result["error"])

    def test_parent_retirement_after_initial_entity_read(self):
        fixture = Fixture()
        original = fixture.memory.read_many
        count = 0
        address = fixture.owner_rows[fixture.owners[6]] + 4

        def retire_parent(operations):
            nonlocal count
            result = original(operations)
            if ("read32", address) in operations:
                count += 1
                if count == 2:
                    fixture.memory.put(address, 2)
            return result

        fixture.memory.read_many = retire_parent
        self.assertFalse(fixture.sample()["qualified"])

    def test_retired_entity(self):
        fixture = Fixture()
        fixture.memory.put(fixture.owner_rows[fixture.owners[4]] + 4, 2)
        self.assertFalse(fixture.sample()["qualified"])

    def test_uninitialized_sensor(self):
        fixture = Fixture()
        fixture.memory.put(fixture.sensors[21] + 0x15, 1, 1)
        self.assertIn("initial authority", fixture.sample()["error"])

    def test_wrong_separate_authored_carrier(self):
        fixture = Fixture()
        fixture.memory.put(0x60300000 + 0x154 + 0x48, 0x02000004)
        self.assertFalse(fixture.sample()["qualified"])

    def test_registry_duplicate_is_not_guessed(self):
        fixture = Fixture()
        fixture.memory.put(0x00400004, 2)
        fixture.memory.words(0x00400008 + 20, [32, 0, 0x634863C2])
        self.assertIn("one exact", fixture.sample()["error"])

    def test_reserved_reference_padding_is_retained(self):
        fixture = Fixture()
        fixture.memory.put(fixture.components[4] + 0xA1C, 0x027F0006)
        result = fixture.sample()
        self.assertTrue(result["qualified"], result)
        self.assertEqual(result["actors"]["4"]["requested_words"][1], 0x027F0006)

    def test_signed_definition_bank_control(self):
        # Independent decoded0020f878 instruction example from SABER correction.
        fixture = Fixture()
        fixture.resource(0x80CC2001, 0x60400000)
        read = reader.Read(reader.Budget(fixture.memory))
        self.assertEqual(reader.resource(read, 0x80CC2001), 0x60400000)
        self.assertIn(("read32", 0x00210000 + 0x661 * 64 + 0x10), read.guards)
        self.assertNotIn(("read32", 0x00210000 + 0x261 * 64 + 0x10), read.guards)

    def test_byte_and_time_bounds(self):
        with patch.object(reader, "MAX_BYTES", 4):
            result = Fixture().sample()
            self.assertFalse(result["qualified"])
            self.assertLessEqual(result["bytes"], 4)
        with patch.object(reader, "MAX_SECONDS", 0):
            self.assertFalse(Fixture().sample()["qualified"])


if __name__ == "__main__":
    unittest.main()
