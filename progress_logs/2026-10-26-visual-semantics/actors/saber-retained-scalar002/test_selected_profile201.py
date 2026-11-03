"""Source-derived pool/child fixture, not captured live CE or visual evidence."""
import json
import unittest

from read_scalar002 import IncoherentRead
from read_selected_profile201 import (
    COMPONENT, PREFIX, PHASE_TWO, POOL, ABSENT, SelectedProfileReader, token_for,
)


class Fixture:
    # Literal expected tokens from native insertion: poolID155, counters22/33,
    # indices5/9. Root export words deliberately are not token/owner aliases.
    ROOT_TOKEN = 0x112AA005
    CHILD_TOKEN = 0x19AAA009

    def __init__(self):
        self.memory = {}
        self.owner = 0x7AFB8001
        self.root = 0x61000000
        self.child = 0x62000000
        self.data = 0x60010000
        self.entity = 0x60300000
        self.actor = dict(owner=self.owner, unit_handle=self.ROOT_TOKEN,
                          definition=0x80CC20BE, actor_handle=0x2002,
                          generation=1, retired=False)
        self.put(POOL, [0, 0, self.data, 24, 8192, 123, 4, 24,
                        ABSENT, ABSENT, 0, 0, 0x155, 0, 0, 0])
        self.install(self.ROOT_TOKEN, 0x122, self.root, parent=ABSENT)
        self.install(self.CHILD_TOKEN, 0x133, self.child, parent=self.ROOT_TOKEN)
        # Root header follows195's role: content definition at+4; entity owner
        # at+3c. Its+14/+1c fields are not child token/owner fields.
        self.put(self.root, [0, 0x80CC20BE, 12, 0x80800906,
                             0xAABBCCDD, 0x12345678, 0, 0x87654321])
        self.put(self.root + 0x3C, [self.owner])
        self.put(self.entity + 0xC, [self.owner])
        self.put(self.entity + 0x3C, [self.ROOT_TOKEN])
        self.put(self.child, [*PREFIX, 0, 0, self.CHILD_TOKEN, 0, self.owner])
        self.put(self.child + 0x180, [COMPONENT, 0x8F4])
        self.memory[self.child + 0x1D0] = 2
        self.put(0x780008F4, [0x2EA8FB98])
        self.put(0x7800095C, [PHASE_TWO])

    def put(self, address, values):
        for index, value in enumerate(values): self.memory[address + 4 * index] = value

    def slot(self, token):
        return self.data + (token & 8191) * 24

    def install(self, token, counter, address, parent, next_root=ABSENT):
        slot = self.slot(token)
        self.put(slot, [0, counter, (slot - address) & ABSENT, parent, 0, next_root])

    def read(self, method, address):
        return self.memory[address]

    def read_many(self, requests):
        return [self.read(*request) for request in requests]

    def resolve(self, client, token):
        assert token == COMPONENT
        return 0x78000000

    def target(self, client, owner, definition):
        assert self.memory[self.entity + 0xC] == owner == self.owner
        assert self.memory[self.root + 4] == definition == 0x80CC20BE
        assert self.memory[self.root + 0x3C] == owner
        return dict(owner=owner, definition=definition, entity=self.entity,
                    unit=self.root, unit_handle=self.memory[self.entity + 0x3C])

    def reader(self, handle=None, expected=None, guard=None):
        return SelectedProfileReader(self, self.resolve, guard or (lambda: dict(self.actor)),
                                     self.target, self.CHILD_TOKEN if handle is None else handle, expected)


class SelectedTests(unittest.TestCase):
    def test_literal_native_tokens_include_both_pool_identity_formats(self):
        self.assertEqual(token_for(0x155, 0x122, 5), 0x112AA005)
        self.assertEqual(token_for(0x155, 0x133, 9), 0x19AAA009)
        self.assertEqual(token_for(0x40000155, 5, 7), 0xA82AA007)

    def test_distinct_owned_root_child_and_high_installed_definition_are_accepted(self):
        f = Fixture()
        row = f.reader().read()
        self.assertEqual(row["selected_profile_hash"], 0x2EA8FB98)
        self.assertEqual(row["component"]["token"], 0x19AAA009)
        self.assertEqual(row["parent"]["token"], 0x112AA005)
        self.assertNotEqual(row["parent"]["prefix"][5], row["parent"]["token"])
        self.assertNotEqual(row["parent"]["prefix"][7], f.owner)

    def test_phase_two_and_zero_profile_roundtrip_do_not_require_engine_unit(self):
        f = Fixture()
        reader = f.reader()
        reader.read()
        f.put(f.child + 0x180, [COMPONENT, 0x95C])
        self.assertEqual(reader.read()["selected_profile_hash"], PHASE_TWO)
        f.put(f.child + 0x180, [COMPONENT, 0x8F4])
        self.assertEqual(reader.read()["selected_profile_hash"], 0x2EA8FB98)

    def test_binding_json_roundtrip_retains_the_same_logical_lifetime(self):
        f = Fixture()
        first = f.reader().read()
        expected = json.loads(json.dumps(first["logical"]))
        self.assertEqual(f.reader(expected=expected).read()["logical"], expected)

    def test_wrong_counter_rejects_unchanged_stale_prefix_and_pointer(self):
        f = Fixture()
        f.put(f.slot(f.CHILD_TOKEN) + 4, [0x134])
        reader = f.reader()
        with self.assertRaisesRegex(RuntimeError, "full pool generation"):
            reader.read()
        rejected = reader.diagnostic["objects"][-1]
        self.assertEqual(rejected["token"], f.CHILD_TOKEN)
        self.assertEqual(rejected["counter"], 0x134)
        self.assertEqual(rejected["slot_words"][1], 0x134)

    def test_encoded_counter_wrap_cannot_reuse_the_captured_child_lifetime(self):
        f = Fixture()
        reader = f.reader()
        reader.read()
        f.put(f.slot(f.CHILD_TOKEN) + 4, [0x233])
        with self.assertRaisesRegex(RuntimeError, "full lifetime"):
            reader.read()

    def test_foreign_parent_is_rejected_even_with_matching_entity_owner_prefix(self):
        f = Fixture()
        f.put(f.slot(f.CHILD_TOKEN) + 12, [0x112AA006])
        with self.assertRaisesRegex(RuntimeError, "outside the exact owned"):
            f.reader().read()

    def test_content_root_cannot_be_adopted_as_the_controller_child(self):
        f = Fixture()
        with self.assertRaisesRegex(RuntimeError, "child prefix token"):
            f.reader(handle=f.ROOT_TOKEN).read()

    def test_foreign_owner_type_and_pool_identity_each_refuse(self):
        for address, value in [(0x6200001C, 99), (0x62000008, 0x80801A80), (POOL + 48, 0x156)]:
            with self.subTest(address=address):
                f = Fixture()
                f.put(address, [value])
                with self.assertRaises(RuntimeError): f.reader().read()

    def test_inactive_parent_fails_the_native_interface_root_filter(self):
        f = Fixture()
        f.put(f.root, [2])
        with self.assertRaisesRegex(RuntimeError, "active-root"):
            f.reader().read()

    def test_global_pool_opaque_count_and_root_flag_changes_do_not_invent_lifetime_drift(self):
        f = Fixture()
        reader = f.reader()
        reader.read()
        f.put(POOL + 20, [124])
        f.put(f.root, [4])  # Active filter bit2 remains clear.
        self.assertEqual(reader.read()["selected_profile_hash"], 0x2EA8FB98)

    def test_unrelated_root_addition_preserves_the_bound_controller_parent(self):
        f = Fixture()
        reader = f.reader()
        reader.read()
        other = 0x112AA006
        f.install(other, 0x122, 0x61100000, parent=ABSENT)
        f.put(0x61100000, [0] * 8)
        f.put(f.slot(f.ROOT_TOKEN) + 20, [other])
        row = reader.read()
        self.assertEqual(row["root_chain"], [f.ROOT_TOKEN, other])
        self.assertEqual(row["logical"]["parent_root"], f.ROOT_TOKEN)

    def test_root_cycle_refuses(self):
        f = Fixture()
        f.put(f.slot(f.ROOT_TOKEN) + 20, [f.ROOT_TOKEN])
        with self.assertRaisesRegex(RuntimeError, "cycle/length"):
            f.reader().read()

    def test_compaction_between_complete_reads_is_allowed(self):
        f = Fixture()
        reader = f.reader()
        before = reader.read()
        new = f.child + 0x1000
        for address, value in list(f.memory.items()):
            if f.child <= address < f.child + 0x1D4:
                f.memory[new + address - f.child] = value
        f.install(f.CHILD_TOKEN, 0x133, new, parent=f.ROOT_TOKEN)
        after = reader.read()
        self.assertNotEqual(before["component"]["address"], after["component"]["address"])
        self.assertEqual(before["logical"], after["logical"])

    def test_own_actor_generation_change_during_read_is_refused(self):
        f = Fixture()
        calls = 0
        def guard():
            nonlocal calls
            calls += 1
            result = dict(f.actor)
            if calls >= 3: result["generation"] = 2
            return result
        with self.assertRaises(IncoherentRead): f.reader(guard=guard).read()

    def test_malformed_selected_pair_is_not_treated_as_a_named_profile(self):
        f = Fixture()
        f.put(f.child + 0x184, [0x95D])
        with self.assertRaisesRegex(RuntimeError, "authored profile"):
            f.reader().read()

    def test_child_counter_change_inside_a_bracket_is_refused_with_original_fields(self):
        f = Fixture()
        original = f.read
        location = f.slot(f.CHILD_TOKEN) + 4
        calls = 0
        def read(method, address):
            nonlocal calls
            if address == location:
                calls += 1
                if calls == 2:
                    f.put(location, [0x134])
            return original(method, address)
        f.read = read
        with self.assertRaises(IncoherentRead):
            f.reader().read()

    def test_parent_inactivation_after_initial_filter_is_refused(self):
        f = Fixture()
        original = f.read
        calls = 0
        def read(method, address):
            nonlocal calls
            if address == f.root:
                calls += 1
                if calls == 2:
                    f.put(f.root, [2])
            return original(method, address)
        f.read = read
        with self.assertRaisesRegex(IncoherentRead, "became inactive"):
            f.reader().read()


if __name__ == "__main__":
    unittest.main()
