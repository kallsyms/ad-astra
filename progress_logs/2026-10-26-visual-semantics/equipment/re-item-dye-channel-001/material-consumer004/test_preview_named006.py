#!/usr/bin/env python3
"""Typed named-map behavior and refusal fixtures; no runtime controls."""

import unittest

import read_preview_named006 as reader
from test_preview_root005 import Memory, SCREEN, WIDGET, PROVIDER, PAYLOAD


COLLECTION, ARRAY, METADATA = 0x30004000, 0x30005000, 0x30006000
PROGRAM = [{"tag": "fixture", "components": [
    {"name_hash": reader.NAME, "uid": "5c3d6b4e5b48dce2"}]}]


def fixture():
    memory = Memory()
    memory.words[reader.MANAGER + 0x880] = 0x01000000
    for offset in (0x78, 0xA0):
        head = reader.MANAGER + offset
        memory.words.update({head: head, head + 4: head})
    head = reader.MANAGER + 0xA0
    memory.block(SCREEN, 0x368)
    memory.words.update({head: SCREEN + 0x360, head + 4: SCREEN + 0x360,
                         SCREEN + 0x360: head, SCREEN + 0x364: head,
                         SCREEN: reader.SCREEN_VTABLE, SCREEN + 8: reader.SCREEN_METADATA,
                         SCREEN + 0x34: COLLECTION})
    memory.block(COLLECTION, 0x58)
    memory.words.update({COLLECTION + 0x4C: ARRAY, COLLECTION + 0x54: 1, ARRAY: WIDGET})
    memory.block(WIDGET, 0x128)
    memory.words.update({WIDGET: reader.VTABLE, WIDGET + 8: reader.METADATA,
                         WIDGET + 0x14: reader.NAME, WIDGET + 0x94: PROVIDER,
                         WIDGET + 0xB8: 0x811C9DC5})
    memory.words[reader.METADATA + 8] = 0x5C3D6B4E
    memory.words[reader.METADATA + 12] = 0x5B48DCE2
    memory.block(PROVIDER, 0x5C)
    memory.words.update({PROVIDER: reader.PROVIDER_VTABLE, PROVIDER + 8: reader.PROVIDER_METADATA,
                         PROVIDER + 0x54: PAYLOAD})
    memory.block(PAYLOAD, 0x48)
    memory.words[PAYLOAD + 0x44] = 0x811C9DC5
    return memory


def snapshot(memory, partial=None, programs=PROGRAM):
    read = reader.ReadBudget(memory)
    result = reader.named_snapshot(read, partial, programs)
    read.recheck()
    return result


class NamedPreviewTests(unittest.TestCase):
    def test_named_route_avoids_child_tree_and_retains_typed_payload(self):
        memory = fixture()
        result = snapshot(memory)
        candidate, = result["candidates"]
        self.assertEqual(candidate["matching_authored_program"], "fixture")
        self.assertEqual(candidate["payload_address"], PAYLOAD)
        self.assertEqual(candidate["output_identifier_word44"], 0x811C9DC5)
        self.assertNotIn(0x811C9DC5, memory.addresses)
        self.assertNotIn(SCREEN + 0x28, memory.addresses)
        self.assertEqual(result["named_entry_visits"], 1)

    def test_unqualified_or_ambiguous_program_does_not_follow_provider(self):
        for programs in ([], PROGRAM * 2):
            with self.subTest(programs=programs):
                memory = fixture()
                candidate, = snapshot(memory, programs=programs)["candidates"]
                self.assertIn("program_limit", candidate)
                self.assertNotIn(PROVIDER, memory.addresses)

    def test_wrong_screen_type_refuses_before_collection(self):
        memory = fixture()
        memory.words[SCREEN + 8] += 4
        with self.assertRaisesRegex(RuntimeError, "screen type"):
            snapshot(memory)
        self.assertNotIn(SCREEN + 0x34, memory.addresses)

    def test_wrong_preview_type_refuses_before_provider(self):
        memory = fixture()
        memory.words[WIDGET + 8] += 4
        with self.assertRaisesRegex(RuntimeError, "different native type"):
            snapshot(memory)
        self.assertNotIn(PROVIDER, memory.addresses)

    def test_foreign_provider_type_is_not_followed(self):
        memory = fixture()
        memory.words[PROVIDER + 8] += 4
        candidate, = snapshot(memory)["candidates"]
        self.assertIn("provider_limit", candidate)
        self.assertNotIn(PROVIDER + 0x54, memory.addresses)

    def test_null_provider_is_finite(self):
        memory = fixture()
        memory.words[WIDGET + 0x94] = 0
        candidate, = snapshot(memory)["candidates"]
        self.assertNotIn("provider_address", candidate)

    def test_parent_lookup_and_repeated_pointer_do_not_duplicate_candidate(self):
        memory = fixture()
        parent = COLLECTION + 0x100
        memory.block(parent, 0x58)
        memory.words.update({COLLECTION + 8: parent, parent + 0x4C: ARRAY,
                             parent + 0x54: 1})
        result = snapshot(memory)
        self.assertEqual((result["collection_count"], result["named_entry_visits"]), (2, 2))
        self.assertEqual(len(result["candidates"]), 1)

    def test_parent_cycle_refuses_with_partial_counts(self):
        memory = fixture()
        memory.words[COLLECTION + 8] = COLLECTION
        partial = {}
        with self.assertRaisesRegex(RuntimeError, "parent cycle"):
            snapshot(memory, partial)
        self.assertEqual(partial["named_entry_visits"], 1)

    def test_count_cap_refuses_before_array(self):
        memory = fixture()
        memory.words[COLLECTION + 0x54] = 513
        with self.assertRaisesRegex(RuntimeError, "entry count"):
            snapshot(memory)
        self.assertNotIn(ARRAY, memory.addresses)

    def test_invalid_component_pointer_refuses(self):
        memory = fixture()
        memory.words[ARRAY] += 1
        with self.assertRaisesRegex(RuntimeError, "aligned"):
            snapshot(memory)

    def test_payload_race_refuses_recheck(self):
        memory = fixture()
        read = reader.ReadBudget(memory)
        reader.named_snapshot(read, expected_programs=PROGRAM)
        memory.words[PAYLOAD + 0x44] ^= 1
        with self.assertRaisesRegex(RuntimeError, "changed"):
            read.recheck()

    def test_screen_backlink_and_ready_guards(self):
        memory = fixture()
        memory.words[SCREEN + 0x364] += 4
        with self.assertRaisesRegex(RuntimeError, "backlink"):
            snapshot(memory)
        memory = fixture()
        memory.words[reader.MANAGER + 0x880] = 0
        with self.assertRaisesRegex(RuntimeError, "not initialized"):
            snapshot(memory)


if __name__ == "__main__":
    unittest.main(verbosity=2)
