"""Source-shaped synthetic guards; no live bytes or visible-effect evidence."""
import unittest
from unittest.mock import patch

from read_profile115 import COMPONENT, PHASE_TWO, PREFIX, ProfileReader, clock_sample
from read_scalar002 import IncoherentRead


class Fixture:
    def __init__(self):
        self.owner = 0x7AFB8001
        self.actor_handle = 0x2002
        self.unit = 0x63000000
        self.controller = 0x64000080
        self.subsystem = 0x65000E00
        self.actor_address = 0x61000000 + 2 * 0x28E0
        self.addresses = {self.actor_handle: self.actor_address, 0x4003: 0x64000000,
                          0x6004: 0x65000000, COMPONENT: 0x78000000}
        self.memory = {}
        self.put(0x01A1E168, [0x61000000, 0x28E0])
        self.put(self.actor_address + 0x2C, [self.actor_handle, self.owner])
        self.put(self.unit + 0x20, [self.actor_handle])
        self.put(self.unit + 0x228, [0x4003, 0x80])
        self.put(self.unit + 0x2CC, [0x6004])
        self.put(self.controller, PREFIX)
        self.put(self.controller + 0x180, [COMPONENT, 0x8F4])
        self.memory[self.controller + 0x1D0] = 2
        self.put(self.subsystem, [self.owner])
        self.memory[self.subsystem + 0xE0] = 0
        self.memory[self.subsystem + 0xE2] = 0
        self.put(self.subsystem + 0xE4, [0x811C9DC5])
        self.put(0x780008F4, [0x2EA8FB98])
        self.put(0x7800095C, [PHASE_TWO])
        self.actor = dict(owner=self.owner, unit_handle=0x8005, definition=0x80CC20BE,
                          actor_handle=self.actor_handle, generation=1, retired=False)

    def put(self, address, values):
        for index, value in enumerate(values):
            self.memory[address + index * 4] = value

    def read(self, kind, address):
        return self.memory[address]

    def read_many(self, requests):
        return [self.read(*request) for request in requests]

    def resolve(self, client, handle):
        return self.addresses[handle]

    def target(self, client, owner, definition):
        assert owner == self.owner and definition == 0x80CC20BE
        return dict(unit=self.unit, unit_handle=0x8005)

    def reader(self, guard=None):
        return ProfileReader(self, self.resolve, guard or (lambda: dict(self.actor)), self.target)


class ProfileTests(unittest.TestCase):
    def test_source_shaped_default_phase_two_and_restored_profile(self):
        f = Fixture()
        reader = f.reader()
        self.assertEqual(reader.read()["selected_profile_hash"], 0x2EA8FB98)
        f.put(f.subsystem + 0xE4, [PHASE_TWO])
        f.put(f.controller + 0x180, [COMPONENT, 0x95C])
        sample = reader.read()
        self.assertEqual(sample["requested_profile_hash"], PHASE_TWO)
        self.assertEqual(sample["selected_pair"], [COMPONENT, 0x95C])
        self.assertEqual(sample["selected_profile_hash"], PHASE_TWO)
        f.put(f.subsystem + 0xE4, [0x811C9DC5])
        f.put(f.controller + 0x180, [COMPONENT, 0x8F4])
        self.assertEqual(reader.read()["selected_profile_hash"], 0x2EA8FB98)

    def test_unit_is_not_actor_pool_or_component_namespace(self):
        f = Fixture()
        f.put(f.unit + 0x20, [0x4003])
        with self.assertRaisesRegex(RuntimeError, "unit and F2"):
            f.reader().read()

    def test_foreign_owner_full_generation_retired_and_controller_definition_refuse(self):
        def foreign(f): f.put(f.subsystem, [f.owner + 8192])
        def generation(f): f.put(f.actor_address + 0x2C, [f.actor_handle + 8192, f.owner])
        def retired(f): f.actor["retired"] = True
        def prefix(f): f.put(f.controller, [COMPONENT, 1412, 0x80801A80])
        for mutate in (foreign, generation, retired, prefix):
            with self.subTest(mutate=mutate.__name__):
                f = Fixture()
                mutate(f)
                with self.assertRaises(RuntimeError): f.reader().read()

    def test_selected_pair_and_installed_hash_are_both_checked(self):
        for address, value in ((0x64000204, 0x95D), (0x780008F4, PHASE_TWO)):
            f = Fixture()
            f.put(address, [value])
            with self.assertRaises(RuntimeError): f.reader().read()

    def test_owner_change_inside_the_bracket_is_not_accepted(self):
        f = Fixture()
        calls = 0
        def guard():
            nonlocal calls
            calls += 1
            state = dict(f.actor)
            if calls >= 3: state["generation"] = 2
            return state
        with self.assertRaisesRegex(RuntimeError, "lifetime changed"):
            f.reader(guard).read()

    def test_selection_transition_is_discarded(self):
        f = Fixture()
        reader = f.reader()
        original = reader.values
        calls = 0
        def values(location):
            nonlocal calls
            calls += 1
            if calls == 2: f.put(f.controller + 0x180, [COMPONENT, 0x95C])
            return original(location)
        reader.values = values
        with self.assertRaises(IncoherentRead): reader.read()

    def test_moving_storage_between_complete_reads_remains_valid(self):
        f = Fixture()
        reader = f.reader()
        first = reader.read()
        old = f.controller
        new = old + 0x1000
        for address, value in list(f.memory.items()):
            if old <= address < old + 0x1D4:
                f.memory[new + address - old] = value
        f.addresses[0x4003] += 0x1000
        second = reader.read()
        self.assertNotEqual(first["addresses"]["controller"], second["addresses"]["controller"])
        self.assertEqual(first["selected_pair"], second["selected_pair"])

    def test_unrelated_action_flags_are_recorded_without_requiring_background_stasis(self):
        f = Fixture()
        reader = f.reader()
        original = reader.values
        calls = 0
        def values(location):
            nonlocal calls
            calls += 1
            f.memory[f.subsystem + 0xE0] = calls
            return original(location)
        reader.values = values
        row = reader.read()
        self.assertEqual(row["action_flags"], 1)
        self.assertEqual(row["final_action_flags"][0], 2)

    def test_relocation_within_one_bracket_refuses_that_observation(self):
        f = Fixture()
        reader = f.reader()
        original = reader.locate
        calls = 0
        def locate():
            nonlocal calls
            calls += 1
            row = original()
            if calls == 2: row["unit"] += 16
            return row
        reader.locate = locate
        with self.assertRaises(IncoherentRead): reader.read()

    def test_tick_timestamps_surround_the_tick_read_not_unrelated_completion_work(self):
        f = Fixture()
        f.put(0x01AB6710, [0x62000000])
        f.put(0x62000004, [30, 0x3D088889, 99])
        with patch("read_profile115.time.time", side_effect=[100.1, 100.2]):
            row = clock_sample(f)
        self.assertEqual(row["ticks"], 99)
        self.assertEqual([row["tick_read_start_unix"], row["tick_read_end_unix"]], [100.1, 100.2])


if __name__ == "__main__":
    unittest.main()
