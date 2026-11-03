"""Source-shaped fixtures for the missing dispatch observation, not live bytes."""
import copy
import unittest

from read_command_buffer078 import CommandBufferReader, NAME, sample_with_dispatch
from read_scalar002 import IncoherentRead
from native_reader002 import resolve_resource


class Memory:
    def __init__(self):
        self.values = {}
        self.hook = None
        self.calls = []

    def read(self, operation, address):
        self.calls.append((operation, address))
        if self.hook is not None:
            self.hook(operation, address)
        return self.values[operation, address]

    def read_many(self, requests):
        return [self.read(*request) for request in requests]

    def put(self, address, values):
        for index, value in enumerate(values):
            self.values["read32", address + index * 4] = value


class ResourceResolverTests(unittest.TestCase):
    def test_signed_definition_reference_uses_native_wider_table(self):
        # Independent PPC-derived operands: 0x80cc2001 -> srawi13 fffc0661,
        # srwi18 3fff, and-with(3fff|3ff) gives index661, slot1.
        memory = Memory()
        memory.values["read32", 0x01896D50] = 0x20000
        memory.values["read32", 0x20000] = 0x30000
        table = 0x30000 + 0x661 * 64
        memory.values["read32", table + 0x10] = 0x10000000
        memory.put(table + 0x30, [0x100, 0xFFFFFFFC])
        memory.values["read32", 0x10000108] = 0x20
        self.assertEqual(resolve_resource(memory, 0x80CC2001), 0x100000E0)
        self.assertNotIn(("read32", 0x30000 + 0x261 * 64 + 0x10), memory.calls)

    def test_positive_runtime_reference_retains_existing_table_and_slot(self):
        memory = Memory()
        memory.values["read32", 0x01896D50] = 0x20000
        memory.values["read32", 0x20000] = 0x30000
        table = 0x30000 + 1 * 64
        memory.values["read32", table + 0x10] = 0x60000000
        memory.put(table + 0x30, [0x40, 0xFFFFFFFC])
        memory.values["read32", 0x60002208] = 0x100
        self.assertEqual(resolve_resource(memory, 0x2088), 0x60002100)


class CommandBufferTests(unittest.TestCase):
    def setUp(self):
        self.memory = Memory()
        self.registry = 0x60008000
        self.definition = 0x10000A64
        self.provider = 0x60050000
        self.sensor = 0x60002600
        self.authority = self.registry + 0x13580
        self.registry_location = 0x01917100 + 0x100 + 345 * 0x40 + 0x30
        self.memory.values["read16", 0x01A1DEC0] = 345
        self.memory.put(0x01917100, [0x100, 0, 0x40])
        self.memory.values["read32", self.registry_location] = self.registry
        self.memory.values["read32", self.registry + 4] = 1
        self.memory.values["read32", 0x60009004] = 0
        self.memory.put(self.registry + 8, [57, 0, 0xD420FC29, 0x2088, 0])
        self.memory.values["read32", self.definition + 0x24] = 0xD420FC29
        self.memory.values["read32", self.definition + 0x2C] = 2
        self.memory.put(self.sensor + 0x24, [0x908, 0x13580])
        self.memory.values["read16", self.sensor + 0x2C] = 345
        self.memory.values["read32", self.authority] = 1
        self.memory.values["read32", self.authority + 0x2C] = 7
        self.memory.values["read32", 0x608D8CB0 + 0xA00] = 7
        for offset, value in [(4, 0), (5, 0), (6, 1)]:
            self.memory.values["read8", self.authority + offset] = value
        self.memory.put(self.authority + 0x5C, [1, NAME, 0, 0, 0, 0])
        self.memory.put(self.provider + 0x844, [4])
        self.memory.put(self.provider + 0x850, [0])
        self.actor = dict(owner=0x3DFB8125, unit_handle=0x4CFAC0C9,
                          definition=0x80CC20BE, actor_handle=0x28F58000,
                          generation=1, retired=0, initial_pending=False,
                          update_pending=False, resource_address=0x608D8CB0,
                          sensor_address=self.sensor,
                          resource_prefix=[0x80CC2001, 0xA64, 0x80800904])
        self.binding = dict(index=345, header=[0x100, 0, 0x40], count=1)
        self.locations = {0x80CC2001: 0x10000000, 0x2088: self.provider}
        self.guard_calls = 0

    def guard(self):
        self.guard_calls += 1
        return copy.deepcopy(self.actor)

    def reader(self, expected=None):
        return CommandBufferReader(self.memory, lambda _client, handle: self.locations[handle],
                                   self.guard, self.binding, expected)

    def test_zero_then_native_buffer_one_is_observable_without_scalar_claim(self):
        reader = self.reader()
        first = reader.read()
        self.assertEqual(first["value"]["vector_words"], [0, 0, 0, 0])
        self.assertTrue(first["value"]["dispatch_gate"])
        self.memory.values["read32", self.authority + 0x64] = 0x3F800000
        second = reader.read()
        self.assertEqual(second["value"]["vector_words"], [0x3F800000, 0, 0, 0])
        self.assertEqual(first["logical"], second["logical"])
        self.assertNotIn("scalar_applied", second)

    def test_file_backed_definition_can_exceed_runtime_heap_ceiling(self):
        self.definition = 0x72200A64
        self.locations[0x80CC2001] = 0x72200000
        self.memory.values["read32", self.definition + 0x24] = 0xD420FC29
        self.memory.values["read32", self.definition + 0x2C] = 2
        self.assertTrue(self.reader().read()["value"]["dispatch_gate"])
        self.locations[0x2088] = 0x72250000
        with self.assertRaisesRegex(RuntimeError, "typed pointer"):
            self.reader().read()

    def test_authority_uses_its_sensor_namespace_and_retains_that_binding(self):
        other_registry = 0x60108000
        other_authority = other_registry + 0x13580
        self.memory.values["read16", self.sensor + 0x2C] = 346
        location = 0x01917100 + 0x100 + 346 * 0x40 + 0x30
        self.memory.values["read32", location] = other_registry
        for (operation, address), value in list(self.memory.values.items()):
            if self.authority <= address < self.authority + 0x908:
                self.memory.values[operation, other_authority + address - self.authority] = value
        reader = self.reader()
        observed = reader.read()
        self.assertEqual(observed["logical"]["authority_registry_index"], 346)
        self.assertEqual(observed["addresses"]["registry"], self.registry)
        self.assertEqual(observed["addresses"]["authority_registry"], other_registry)
        self.assertTrue(observed["value"]["dispatch_gate"])
        self.memory.values["read16", self.sensor + 0x2C] = 345
        with self.assertRaisesRegex(RuntimeError, "logical binding changed"):
            reader.read()

    def test_both_mask_bits_are_required_and_false_is_retained(self):
        for first, second, wanted in [(0, 0, False), (4, 4, False), (4, 0, True)]:
            with self.subTest(first=first, second=second):
                self.memory.values["read32", self.provider + 0x844] = first
                self.memory.values["read32", self.provider + 0x850] = second
                self.assertEqual(self.reader().read()["value"]["dispatch_gate"], wanted)

    def test_received_marker_without_applied_cache_is_retained_and_refuses_baseline(self):
        from read_command_buffer078 import require_dispatch_baseline
        import time
        self.memory.values["read32", self.authority + 0x2C] = 8
        observed = self.reader().read()
        self.assertEqual(observed["value"]["route_update_marker"], 8)
        self.assertEqual(observed["value"]["applied_route_marker"], 7)
        self.assertTrue(observed["value"]["dispatch_gate"])
        with self.assertRaisesRegex(RuntimeError, "applied cache"):
            require_dispatch_baseline(dict(read_end_unix=time.time(), incoming=observed))

    def test_unrelated_provider_bits_do_not_create_false_drift(self):
        count = 0

        def background(_operation, address):
            nonlocal count
            if address == self.provider + 0x844:
                count += 1
                if count == 2:
                    self.memory.values["read32", address] = 12

        self.memory.hook = background
        result = self.reader().read()
        self.assertTrue(result["value"]["dispatch_gate"])
        self.assertEqual(result["final_mask_words"], [12, 0])

    def test_target_mask_or_argument_change_inside_bracket_discards(self):
        for offset, replacement in [(0x844, 0), (0x64, 0x3F800000)]:
            with self.subTest(offset=offset):
                self.setUp()
                address = self.provider + offset if offset == 0x844 else self.authority + offset
                count = 0

                def change(_operation, current):
                    nonlocal count
                    if current == address:
                        count += 1
                        if count == 2:
                            self.memory.values["read32", address] = replacement

                self.memory.hook = change
                with self.assertRaises(IncoherentRead):
                    self.reader().read()

    def test_provider_may_move_between_samples_but_not_inside_one(self):
        reader = self.reader()
        first = reader.read()
        self.memory.put(0x60060000 + 0x844, [4])
        self.memory.put(0x60060000 + 0x850, [0])
        self.locations[0x2088] = 0x60060000
        second = reader.read()
        self.assertEqual(first["logical"], second["logical"])
        self.assertNotEqual(first["addresses"]["provider"], second["addresses"]["provider"])

        original_guard = self.guard

        def move():
            result = original_guard()
            if self.guard_calls % 2 == 0:
                self.locations[0x2088] = self.provider
            return result

        reader.guard = move
        with self.assertRaises(IncoherentRead):
            reader.read()

    def test_missing_or_foreign_provider_and_changed_registry_refuse(self):
        for address, operation, replacement in [
                (self.registry + 0x10, "read32", 0x12345678),
                (self.registry + 0x14, "read32", 0xFFFFFFFF),
                (self.sensor + 0x2C, "read16", 0),
                (self.sensor + 0x24, "read32", 0x900),
                (self.registry_location, "read32", 0x60009000)]:
            with self.subTest(address=hex(address)):
                self.setUp()
                self.memory.values[operation, address] = replacement
                with self.assertRaises(RuntimeError):
                    self.reader().read()

    def test_direct_index_bound_and_argument_identity_refuse(self):
        for address, replacement in [
                (self.definition + 0x2C, 128),
                (self.definition + 0x2C, 0xFFFFFFFF),
                (self.authority, 2),
                (self.authority + 0x5C, 5),
                (self.authority + 0x60, 0xDEADBEEF),
                (self.authority + 0x64, 0x7FC00000),
                (self.authority + 0x68, 1)]:
            with self.subTest(address=hex(address), replacement=replacement):
                self.setUp()
                self.memory.values["read32", address] = replacement
                with self.assertRaises(RuntimeError):
                    self.reader().read()

    def test_disabled_wrong_owner_and_new_generation_refuse(self):
        self.memory.values["read8", self.authority + 6] = 0
        with self.assertRaises(RuntimeError):
            self.reader().read()
        self.setUp()
        original_guard = self.guard

        def wrong_owner():
            value = original_guard()
            if self.guard_calls == 2:
                value["owner"] += 1
            return value

        reader = self.reader()
        reader.guard = wrong_owner
        with self.assertRaises(RuntimeError):
            reader.read()

    def test_saved_logical_binding_cannot_follow_a_replaced_provider(self):
        reader = self.reader()
        expected = reader.read()["logical"]
        self.memory.values["read32", self.registry + 0x14] = 0x2089
        self.locations[0x2089] = self.provider
        with self.assertRaises(RuntimeError):
            self.reader(expected).read()

    def test_timed_reads_use_the_captured_provider_row_without_registry_rescan(self):
        self.binding["count"] = 2
        self.memory.values["read32", self.registry + 4] = 2
        second = self.registry + 8 + 20
        self.memory.put(second, [3, 57, 0x12345678, 0x2089, 0])
        reader = self.reader()
        reader.read()
        self.assertTrue(any(second <= address < second + 20 for _, address in self.memory.calls))
        self.memory.calls.clear()
        reader.read()
        self.assertFalse(any(second <= address < second + 20 for _, address in self.memory.calls))

    def test_scalar_read_is_surrounded_by_matching_incoming_brackets(self):
        from types import SimpleNamespace
        import time
        reader = self.reader()
        self.memory.values["read32", self.authority + 0x64] = 0x3F800000
        sample = sample_with_dispatch(SimpleNamespace(read=lambda: {
            "value": 0.0, "read_end_unix": time.time()}), reader)
        self.assertEqual(sample["value"], 0.0)
        self.assertEqual(sample["incoming"]["value"]["vector_words"][0], 0x3F800000)
        self.assertTrue(sample["incoming"]["value"]["dispatch_gate"])

        def changing_scalar():
            self.memory.values["read32", self.authority + 0x64] = 0
            return {"value": 0.0}

        with self.assertRaises(IncoherentRead) as caught:
            sample_with_dispatch(SimpleNamespace(read=changing_scalar), reader)
        self.assertIn("before", caught.exception.dispatch_brackets)
        self.assertIn("after", caught.exception.dispatch_brackets)


if __name__ == "__main__":
    unittest.main()
